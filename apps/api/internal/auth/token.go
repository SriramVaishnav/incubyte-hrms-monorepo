package auth

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/respond"
	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenLifetime = 12 * time.Hour
	tokenIssuer   = "acme-hrms"
)

type contextKey struct{}

type Tokens struct {
	secret []byte
	now    func() time.Time
}

func NewTokens(secret string) *Tokens {
	return &Tokens{secret: []byte(secret), now: time.Now}
}

func (t *Tokens) Issue(userID int64) (string, error) {
	issuedAt := t.now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    tokenIssuer,
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(issuedAt.Add(tokenLifetime)),
	}).SignedString(t.secret)
}

func (t *Tokens) Verify(token string) (int64, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(t.now))
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(claims.Subject, 10, 64)
}

func (t *Tokens) Require(next http.Handler) http.Handler {
	return respond.Handle(func(w http.ResponseWriter, r *http.Request) error {
		token, hasBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !hasBearer {
			return apperr.New(http.StatusUnauthorized, "sign in to continue")
		}
		userID, err := t.Verify(token)
		if err != nil {
			return apperr.New(http.StatusUnauthorized, "session has expired, sign in again")
		}
		next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), userID)))
		return nil
	})
}

func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, contextKey{}, userID)
}

func UserID(ctx context.Context) *int64 {
	if userID, present := ctx.Value(contextKey{}).(int64); present {
		return &userID
	}
	return nil
}
