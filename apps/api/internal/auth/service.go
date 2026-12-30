package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	codeLifetime       = 10 * time.Minute
	codeResendWait     = time.Minute
	maxFailedAttempts  = 5
	minPasswordLength  = 8
	maxPasswordBytes   = 72
	maxNameLength      = 80
	codeUpperBound     = 1_000_000
	unverifiedMessage  = "verify your email to continue"
	credentialsMessage = "email or password is incorrect"
)

const (
	demoName  = "Demo HR Manager"
	demoEmail = "demo@acme.example"
)

type CodeSender interface {
	SendCode(ctx context.Context, email, name, code string) error
}

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Session struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Signup struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Verification struct {
	Credentials
	Code string `json:"code"`
}

type account struct {
	User
	PasswordHash string
	IsVerified   bool
}

type Service struct {
	pool            *pgxpool.Pool
	tokens          *Tokens
	sender          CodeSender
	codeSecret      []byte
	now             func() time.Time
	hashCost        int
	placeholderHash []byte
}

func NewService(pool *pgxpool.Pool, tokens *Tokens, sender CodeSender, codeSecret string) *Service {
	return newService(pool, tokens, sender, codeSecret, bcrypt.DefaultCost)
}

func newService(pool *pgxpool.Pool, tokens *Tokens, sender CodeSender, codeSecret string, hashCost int) *Service {
	placeholder, err := bcrypt.GenerateFromPassword([]byte("placeholder"), hashCost)
	if err != nil {
		panic(err)
	}
	return &Service{
		pool: pool, tokens: tokens, sender: sender, codeSecret: []byte(codeSecret),
		now: time.Now, hashCost: hashCost, placeholderHash: placeholder,
	}
}

func (s *Signup) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	s.Email = normalizeEmail(s.Email)
	fields := map[string]string{}
	if s.Name == "" || len([]rune(s.Name)) > maxNameLength {
		fields["name"] = "is required and must be under 80 characters"
	}
	if address, err := mail.ParseAddress(s.Email); err != nil || address.Address != s.Email {
		fields["email"] = "must be a valid email"
	}
	switch {
	case len([]rune(s.Password)) < minPasswordLength:
		fields["password"] = "must be at least 8 characters"
	case len(s.Password) > maxPasswordBytes:
		fields["password"] = "is too long"
	}
	if len(fields) > 0 {
		return apperr.Invalid(fields)
	}
	return nil
}

func (s *Service) SignUp(ctx context.Context, signup Signup) error {
	if err := signup.Validate(); err != nil {
		return err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(signup.Password), s.hashCost)
	if err != nil {
		return err
	}
	created := User{Name: signup.Name, Email: signup.Email}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)
		ON CONFLICT (email) DO UPDATE SET name = excluded.name, password_hash = excluded.password_hash
		WHERE users.verified_at IS NULL
		RETURNING id`, signup.Name, signup.Email, string(passwordHash)).Scan(&created.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.Conflict("an account with this email already exists, sign in instead")
	}
	if err != nil {
		return err
	}
	return s.sendCode(ctx, created)
}

func (s *Service) LogIn(ctx context.Context, credentials Credentials) (Session, error) {
	found, err := s.authenticate(ctx, credentials)
	if err != nil {
		return Session{}, err
	}
	if !found.IsVerified {
		if err := s.sendCode(ctx, found.User); err != nil && !isTooSoon(err) {
			return Session{}, err
		}
		return Session{}, apperr.New(http.StatusForbidden, unverifiedMessage)
	}
	return s.startSession(found.User)
}

func (s *Service) ResendCode(ctx context.Context, credentials Credentials) error {
	found, err := s.authenticate(ctx, credentials)
	if err != nil {
		return err
	}
	if found.IsVerified {
		return apperr.Conflict("this email is already verified, sign in instead")
	}
	return s.sendCode(ctx, found.User)
}

func (s *Service) Verify(ctx context.Context, verification Verification) (Session, error) {
	found, err := s.authenticate(ctx, verification.Credentials)
	if err != nil {
		return Session{}, err
	}
	if found.IsVerified {
		return s.startSession(found.User)
	}

	var storedHash []byte
	var expiresAt time.Time
	err = s.pool.QueryRow(ctx, `
		UPDATE verification_codes SET failed_attempts = failed_attempts + 1
		WHERE user_id = $1 AND failed_attempts < $2
		RETURNING code_hash, expires_at`, found.ID, maxFailedAttempts).Scan(&storedHash, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, apperr.New(http.StatusTooManyRequests, "too many wrong codes, request a new one")
	}
	if err != nil {
		return Session{}, err
	}
	if s.now().After(expiresAt) {
		return Session{}, apperr.Invalid(map[string]string{"code": "has expired, request a new one"})
	}
	if !hmac.Equal(storedHash, s.hashCode(found.ID, strings.TrimSpace(verification.Code))) {
		return Session{}, apperr.Invalid(map[string]string{"code": "is not correct"})
	}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET verified_at = $2 WHERE id = $1`, found.ID, s.now()); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM verification_codes WHERE user_id = $1`, found.ID)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return s.startSession(found.User)
}

func (s *Service) StartDemo(ctx context.Context) (Session, error) {
	demo := User{Name: demoName, Email: demoEmail}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, verified_at) VALUES ($1, $2, '', now())
		ON CONFLICT (email) DO UPDATE SET name = excluded.name
		RETURNING id`, demo.Name, demo.Email).Scan(&demo.ID)
	if err != nil {
		return Session{}, err
	}
	return s.startSession(demo)
}

func (s *Service) authenticate(ctx context.Context, credentials Credentials) (account, error) {
	rejected := apperr.New(http.StatusUnauthorized, credentialsMessage)
	var found account
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, email, password_hash, verified_at IS NOT NULL FROM users WHERE email = $1`,
		normalizeEmail(credentials.Email)).Scan(&found.ID, &found.Name, &found.Email, &found.PasswordHash, &found.IsVerified)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(s.placeholderHash, []byte(credentials.Password))
		return account{}, rejected
	}
	if err != nil {
		return account{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(found.PasswordHash), []byte(credentials.Password)) != nil {
		return account{}, rejected
	}
	return found, nil
}

func (s *Service) sendCode(ctx context.Context, user User) error {
	number, err := rand.Int(rand.Reader, big.NewInt(codeUpperBound))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", number)
	sentAt := s.now()

	saved, err := s.pool.Exec(ctx, `
		INSERT INTO verification_codes (user_id, code_hash, sent_at, expires_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET
			code_hash = excluded.code_hash, sent_at = excluded.sent_at, expires_at = excluded.expires_at, failed_attempts = 0
		WHERE verification_codes.sent_at <= $5`,
		user.ID, s.hashCode(user.ID, code), sentAt, sentAt.Add(codeLifetime), sentAt.Add(-codeResendWait))
	if err != nil {
		return err
	}
	if saved.RowsAffected() == 0 {
		return apperr.New(http.StatusTooManyRequests, "a code was just sent, wait a minute before asking again")
	}
	if err := s.sender.SendCode(ctx, user.Email, user.Name, code); err != nil {
		_, cleanupErr := s.pool.Exec(ctx, `DELETE FROM verification_codes WHERE user_id = $1`, user.ID)
		return errors.Join(fmt.Errorf("send verification code: %w", err), cleanupErr)
	}
	return nil
}

func (s *Service) startSession(user User) (Session, error) {
	token, err := s.tokens.Issue(user.ID)
	return Session{Token: token, User: user}, err
}

func (s *Service) hashCode(userID int64, code string) []byte {
	mac := hmac.New(sha256.New, s.codeSecret)
	fmt.Fprintf(mac, "%d:%s", userID, code)
	return mac.Sum(nil)
}

func isTooSoon(err error) bool {
	var appError *apperr.Error
	return errors.As(err, &appError) && appError.Status == http.StatusTooManyRequests
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
