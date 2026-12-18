package model

import (
	"crypto/rand"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Some field in struct are nullable, they data type will be represent by using
// *time.Time to prevent a scan error when they are null.
type User struct {
	ID          string
	Email       string
	Password    string
	Username    string
	AvatarURL   string
	Bio         string
	Role        Role
	TrustedAt   *time.Time
	TrustLostAt *time.Time
	BannedUntil *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// UserAcceptableEdit lists the User fields that UserRepository.Update is allowed to change.
// A field that is missing here (like ID) can never be changed.
var UserAcceptableEdit = map[string]bool{
	"Email":       true,
	"Username":    true,
	"Password":    true,
	"AvatarURL":   true,
	"Bio":         true,
	"Role":        true,
	"TrustedAt":   true,
	"TrustLostAt": true,
	"BannedUntil": true,
	"CreatedAt":   true,
	"UpdatedAt":   true,
	"DeletedAt":   true,
}

// NewUser builds a new User. passwordHash must already be hashed (see HashPassword).
// ID is a random UUID v4, Role is RoleUser, and CreatedAt and UpdatedAt are
// set to now (UTC).
func NewUser(username, passwordHash, email string) User {
	now := time.Now().UTC()
	return User{
		ID:        newID(),
		Email:     email,
		Password:  passwordHash,
		Username:  username,
		Role:      RoleUser,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// newID returns a random UUID v4 string.
func newID() string {
	var b [16]byte
	rand.Read(b[:])             // never returns an error since Go 1.24
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// HashPassword hashes a raw password with bcrypt so it can be stored.
// Check a login with bcrypt.CompareHashAndPassword(hash, password).
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
