package auth

import (
	"context"
	"log"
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

// UserIDFromContext returns the ID of the logged-in user that Middleware put
// in ctx. ok is false if the request did not go through Middleware.
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ctxKey{}).(string)
	return id, ok
}
