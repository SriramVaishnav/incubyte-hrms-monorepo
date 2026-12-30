package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/testdb"
	"golang.org/x/crypto/bcrypt"
)

type inbox struct {
	codes []string
	err   error
}

func (i *inbox) SendCode(_ context.Context, _, _, code string) error {
	if i.err != nil {
		return i.err
	}
	i.codes = append(i.codes, code)
	return nil
}

func (i *inbox) latest() string {
	return i.codes[len(i.codes)-1]
}

type clock struct{ current time.Time }

func (c *clock) advance(duration time.Duration) { c.current = c.current.Add(duration) }

func newTestService(t *testing.T) (*Service, *inbox, *clock) {
	t.Helper()
	received := &inbox{}
	testClock := &clock{current: time.Now()}
	service := newService(testdb.New(t), NewTokens("token-secret"), received, "code-secret", bcrypt.MinCost)
	service.now = func() time.Time { return testClock.current }
	return service, received, testClock
}

func assertStatus(t *testing.T, name string, err error, want int) {
	t.Helper()
	var appError *apperr.Error
	if !errors.As(err, &appError) || appError.Status != want {
		t.Errorf("%s: error = %v, want status %d", name, err, want)
	}
}

func differentCode(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

var (
	signup      = Signup{Name: "Asha", Email: "Asha@acme.example", Password: "correct horse"}
	credentials = Credentials{Email: "asha@acme.example", Password: "correct horse"}
)

func TestSignUpThenVerify(t *testing.T) {
	service, received, _ := newTestService(t)
	ctx := context.Background()

	if err := service.SignUp(ctx, signup); err != nil {
		t.Fatal(err)
	}
	_, err := service.LogIn(ctx, credentials)
	assertStatus(t, "login before verifying", err, http.StatusForbidden)

	_, err = service.Verify(ctx, Verification{credentials, differentCode(received.latest())})
	assertStatus(t, "wrong code", err, http.StatusUnprocessableEntity)

	_, err = service.Verify(ctx, Verification{Credentials{credentials.Email, "someone else"}, received.latest()})
	assertStatus(t, "right code with wrong password", err, http.StatusUnauthorized)

	session, err := service.Verify(ctx, Verification{credentials, received.latest()})
	if err != nil || session.User.Email != "asha@acme.example" {
		t.Fatalf("verify = %+v, %v", session, err)
	}
	if userID, err := service.tokens.Verify(session.Token); err != nil || userID != session.User.ID {
		t.Errorf("token user = %d, %v", userID, err)
	}

	if _, err := service.LogIn(ctx, credentials); err != nil {
		t.Errorf("login after verifying: %v", err)
	}
	_, err = service.LogIn(ctx, Credentials{credentials.Email, "wrong password"})
	assertStatus(t, "wrong password", err, http.StatusUnauthorized)
	_, err = service.LogIn(ctx, Credentials{"nobody@acme.example", "wrong password"})
	assertStatus(t, "unknown email", err, http.StatusUnauthorized)
	assertStatus(t, "second signup", service.SignUp(ctx, signup), http.StatusConflict)
}

func TestCodeLimits(t *testing.T) {
	service, received, testClock := newTestService(t)
	ctx := context.Background()
	if err := service.SignUp(ctx, signup); err != nil {
		t.Fatal(err)
	}

	assertStatus(t, "resend too soon", service.ResendCode(ctx, credentials), http.StatusTooManyRequests)

	testClock.advance(codeLifetime + time.Second)
	_, err := service.Verify(ctx, Verification{credentials, received.latest()})
	assertStatus(t, "expired code", err, http.StatusUnprocessableEntity)

	if err := service.ResendCode(ctx, credentials); err != nil {
		t.Fatal(err)
	}
	for range maxFailedAttempts {
		_, err := service.Verify(ctx, Verification{credentials, differentCode(received.latest())})
		assertStatus(t, "wrong code", err, http.StatusUnprocessableEntity)
	}
	_, err = service.Verify(ctx, Verification{credentials, received.latest()})
	assertStatus(t, "locked code", err, http.StatusTooManyRequests)

	testClock.advance(codeResendWait)
	if err := service.ResendCode(ctx, credentials); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Verify(ctx, Verification{credentials, received.latest()}); err != nil {
		t.Errorf("fresh code: %v", err)
	}
}

func TestFailedEmailCanBeRetriedImmediately(t *testing.T) {
	service, received, _ := newTestService(t)
	ctx := context.Background()
	received.err = errors.New("provider down")
	if err := service.SignUp(ctx, signup); err == nil {
		t.Fatal("expected the send failure to be reported")
	}
	received.err = nil
	if err := service.SignUp(ctx, signup); err != nil {
		t.Errorf("retry: %v", err)
	}
}

func TestDemoAccountHasNoPassword(t *testing.T) {
	service, _, _ := newTestService(t)
	ctx := context.Background()
	first, err := service.StartDemo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.StartDemo(ctx)
	if err != nil || first.User != second.User {
		t.Errorf("demo users differ: %+v, %+v, %v", first.User, second.User, err)
	}
	_, err = service.LogIn(ctx, Credentials{demoEmail, ""})
	assertStatus(t, "demo password login", err, http.StatusUnauthorized)
}

func TestSignupValidate(t *testing.T) {
	invalid := Signup{Name: " ", Email: "nope", Password: "short"}
	var appError *apperr.Error
	if err := invalid.Validate(); !errors.As(err, &appError) || len(appError.Fields) != 3 {
		t.Errorf("error = %+v", appError)
	}
}

func TestRequireToken(t *testing.T) {
	tokens := NewTokens("token-secret")
	valid, _ := tokens.Issue(42)
	forged, _ := NewTokens("other-secret").Issue(42)
	past := NewTokens("token-secret")
	past.now = func() time.Time { return time.Now().Add(-tokenLifetime - time.Minute) }
	expired, _ := past.Issue(42)

	for name, tt := range map[string]struct {
		header string
		want   int
	}{
		"valid":   {"Bearer " + valid, http.StatusOK},
		"missing": {"", http.StatusUnauthorized},
		"forged":  {"Bearer " + forged, http.StatusUnauthorized},
		"expired": {"Bearer " + expired, http.StatusUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Authorization", tt.header)
			recorder := httptest.NewRecorder()
			tokens.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if userID := UserID(r.Context()); userID == nil || *userID != 42 {
					t.Errorf("user id = %v", userID)
				}
			})).ServeHTTP(recorder, request)
			if recorder.Code != tt.want {
				t.Errorf("status = %d, want %d", recorder.Code, tt.want)
			}
		})
	}
}
