package auth

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

type Claims struct {
	jwt.RegisteredClaims
}

// NewTokenManager returns a TokenManager that signs tokens with secret.
// Each token is valid for ttl after it is issued.
func NewTokenManager(secret string, ttl time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), ttl: ttl}
}

// Generate returns a new signed token for the user with ID userID, valid
// for the TokenManager's ttl from now.
func (tm *TokenManager) Generate(userID string) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tm.ttl)),
			Issuer:    "neetneko",
		},
	})
	s, err := t.SignedString(tm.secret)
	if err != nil {
		return "", err
	}

	return s, nil
}

// Parse checks tokenString's signature and expiry and returns its claims.
// It fails if the token was not signed with this TokenManager's secret with
// HS256, is malformed, or has expired.
func (tm *TokenManager) Parse(tokenString string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return tm.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		return nil, err
	}
	return claims, nil
}

func (tm *TokenManager) SessionCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     "SessionID",
		Value:    token,
		Path:     "/",
		MaxAge:   int(tm.ttl.Seconds()),
		SameSite: http.SameSiteDefaultMode,
		Secure:   true,
		HttpOnly: true,
	}
}
