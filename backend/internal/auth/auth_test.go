package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/model"
)

func TestGenerateAndParse(t *testing.T) {
	tm := auth.NewTokenManager("secret", time.Minute)
	token, err := tm.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-1" {
		t.Errorf("Subject = %q, want %q", claims.Subject, "user-1")
	}
}

func TestParseWrongSecret(t *testing.T) {
	token, _ := auth.NewTokenManager("secret", time.Minute).Generate("user-1")
	if _, err := auth.NewTokenManager("other", time.Minute).Parse(token); err == nil {
		t.Error("expected error for token signed with another secret")
	}
}

func TestParseExpired(t *testing.T) {
	tm := auth.NewTokenManager("secret", -time.Minute)
	token, _ := tm.Generate("user-1")
	if _, err := tm.Parse(token); err == nil {
		t.Error("expected error for expired token")
	}
}

func TestMiddleware(t *testing.T) {
	tm := auth.NewTokenManager("secret", time.Minute)
	var gotID string
	h := tm.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID, _ = auth.UserIDFromContext(r.Context())
	}))

	t.Run("no cookie", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/me", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("code = %d, want 401", rec.Code)
		}
	})

	t.Run("bad token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/me", nil)
		req.AddCookie(&http.Cookie{Name: "SessionID", Value: "garbage"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("code = %d, want 401", rec.Code)
		}
	})

	t.Run("valid token", func(t *testing.T) {
		token, _ := tm.Generate("user-1")
		req := httptest.NewRequest("GET", "/me", nil)
		req.AddCookie(&http.Cookie{Name: "SessionID", Value: token})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("code = %d, want 200", rec.Code)
		}
		if gotID != "user-1" {
			t.Errorf("user ID in context = %q, want %q", gotID, "user-1")
		}
		if c := rec.Result().Cookies(); len(c) != 0 {
			t.Errorf("fresh token should not be refreshed, got %v", c)
		}
	})

	t.Run("token past half life is refreshed", func(t *testing.T) {
		// Same secret, but only 20s left: under half of the 60s TTL.
		old, _ := auth.NewTokenManager("secret", 20*time.Second).Generate("user-1")
		req := httptest.NewRequest("GET", "/me", nil)
		req.AddCookie(&http.Cookie{Name: "SessionID", Value: old})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("code = %d, want 200", rec.Code)
		}
		c := rec.Result().Cookies()
		if len(c) != 1 || c[0].Value == "" || c[0].Value == old || !c[0].HttpOnly || c[0].MaxAge != 60 {
			t.Errorf("expected a refreshed HttpOnly session cookie, got %v", c)
		}
	})
}

// fakeRoles answers RoleOf from a map, or with err if it is set.
type fakeRoles struct {
	roles map[string]string
	err   error
}

func (f fakeRoles) RoleOf(ctx context.Context, userID string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	role, ok := f.roles[userID]
	if !ok {
		return "", sql.ErrNoRows
	}
	return role, nil
}

func TestRequireRole(t *testing.T) {
	tm := auth.NewTokenManager("secret", time.Minute)
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	roles := fakeRoles{roles: map[string]string{"mod-1": "moderator", "user-1": "user"}}

	tests := []struct {
		name   string
		l      fakeRoles
		userID string
		want   int
	}{
		{"high enough", roles, "mod-1", http.StatusOK},
		{"too low", roles, "user-1", http.StatusForbidden},
		{"user deleted", roles, "gone", http.StatusUnauthorized},
		{"database down", fakeRoles{err: errors.New("db down")}, "mod-1", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := tm.Middleware(auth.RequireRole(tt.l, model.RoleModerator)(ok))
			token, _ := tm.Generate(tt.userID)
			req := httptest.NewRequest("POST", "/tag", nil)
			req.AddCookie(&http.Cookie{Name: "SessionID", Value: token})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("code = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
