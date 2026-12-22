package auth

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"neetneko/backend/internal/model"
	"net/http"
	"time"
)

type ctxKey struct{}

// Middleware lets a request through to next only if it carries a valid
// SessionID cookie, and answers 401 otherwise. next can read the user's ID
// with UserIDFromContext.
//
// Sessions slide: once a token is past half its life, the response carries a
// fresh SessionID cookie, so an active user stays logged in and an idle one
// is logged out when the token expires.
func (tm *TokenManager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := r.Cookie("SessionID")
		if err != nil {
			log.Print(err)
			http.Error(w, "missing bearer token", http.StatusUnauthorized)
			// Redirect to Login Page.
			return
		}

		tokenstring := token.Value
		claims, err := tm.Parse(tokenstring)
		if err != nil {
			log.Print(err)
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		if claims.ExpiresAt == nil || time.Until(claims.ExpiresAt.Time) < tm.ttl/2 {
			if fresh, err := tm.Generate(claims.Subject); err == nil {
				http.SetCookie(w, tm.SessionCookie(fresh))
			}
		}

		ctx := context.WithValue(r.Context(), ctxKey{}, claims.Subject)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type lookup interface {
	RoleOf(ctx context.Context, userID string) (string, error)
}

// TODO: add RequireRole(lookup, minRole) for routes that need a minimum role
// (e.g. creating, editing and deleting tags: moderator and above). Stack it
// after Middleware so the user ID is already in the context.
//   - Look the role up from the database on every request (lookup is a small
//     interface like RoleOf(ctx, userID), so auth does not import repository).
//     Do not put the role in the JWT: a demoted user would keep the old role
//     until their token expires.
//   - Compare by rank (user < moderator < community_manager < owner), with
//     the ranks kept next to the Role enum in model/enums.go.
//   - Answer 403 if the role is too low, 401 if the user no longer exists.
//   - Checks that depend on a specific item (only the author may edit their
//     novel) stay in the service layer.
func RequireRole(l lookup, minRole model.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			role, err := l.RoleOf(r.Context(), userID)
			if errors.Is(err, sql.ErrNoRows) {
				// The token is valid but the user was deleted since.
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			if err != nil {
				log.Print(err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			if !model.Role(role).AtLeast(minRole) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// UserIDFromContext returns the ID of the logged-in user that Middleware put
// in ctx. ok is false if the request did not go through Middleware.
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ctxKey{}).(string)
	return id, ok
}
