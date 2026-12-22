package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"neetneko/backend/internal/model"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// UserRepository reads and writes the user table.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository returns a UserRepository that uses db.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateTable creates the user table if it does not exist yet.
// It is safe to call on every startup.
func (r *UserRepository) CreateTable(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS user (
			id text PRIMARY KEY,
			email text UNIQUE,
			password text,
			username text UNIQUE,
			avatar_url text,
			bio text,
			role text NOT NULL CHECK(role IN ('moderator', 'community_manager', 'owner', 'user')) DEFAULT 'user',
			trusted_at datetime,
			trust_lost_at datetime,
			banned_until datetime,
			created_at datetime NOT NULL,
			updated_at datetime NOT NULL,
			deleted_at datetime
		);
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetByUsername looks up the user with the given username and returns it.
// The password hash is not loaded, so Password is empty.
// A user waiting to be deleted is still returned, with DeletedAt set; hiding
// them is up to the caller.
// It returns sql.ErrNoRows if there is no user with that username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	// List the columns instead of SELECT *, so the order always matches Scan.
	row := r.db.QueryRowContext(ctx, `
		SELECT id, email, username, avatar_url, bio, role,
		       trusted_at, trust_lost_at, banned_until,
		       created_at, updated_at, deleted_at
		FROM user
		WHERE username = ?;
	`, username)

	var u model.User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.Username,
		&u.AvatarURL,
		&u.Bio,
		&u.Role,
		&u.TrustedAt,
		&u.TrustLostAt,
		&u.BannedUntil,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	)

	if err != nil {
		return nil, err // sql.ErrNoRows when the user does not exist
	}

	return &u, nil
}

// GetByEmail looks up the user with the given email and returns it.
// The password hash is not loaded, so Password is empty.
// A user waiting to be deleted is still returned, with DeletedAt set; hiding
// them is up to the caller.
// It returns sql.ErrNoRows if there is no user with that email.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	// List the columns instead of SELECT *, so the order always matches Scan.
	row := r.db.QueryRowContext(ctx, `
		SELECT id, email, username, avatar_url, bio, role,
		       trusted_at, trust_lost_at, banned_until,
		       created_at, updated_at, deleted_at
		FROM user
		WHERE email = ?;
	`, email)

	var u model.User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.Username,
		&u.AvatarURL,
		&u.Bio,
		&u.Role,
		&u.TrustedAt,
		&u.TrustLostAt,
		&u.BannedUntil,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	)

	if err != nil {
		return nil, err // sql.ErrNoRows when the user does not exist
	}

	return &u, nil
}

// GetByUUID looks up the user with the given ID (a UUID) and returns it.
// The password hash is not loaded, so Password is empty.
// A user waiting to be deleted is still returned, with DeletedAt set; hiding
// them is up to the caller.
// It returns sql.ErrNoRows if there is no user with that ID.
func (r *UserRepository) GetByUUID(ctx context.Context, id string) (*model.User, error) {
	// List the columns instead of SELECT *, so the order always matches Scan.
	row := r.db.QueryRowContext(ctx, `
		SELECT id, email, username, avatar_url, bio, role,
		       trusted_at, trust_lost_at, banned_until,
		       created_at, updated_at, deleted_at
		FROM user
		WHERE id = ?;
	`, id)

	var u model.User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.Username,
		&u.AvatarURL,
		&u.Bio,
		&u.Role,
		&u.TrustedAt,
		&u.TrustLostAt,
		&u.BannedUntil,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	)

	if err != nil {
		return nil, err // sql.ErrNoRows when the user does not exist
	}

	return &u, nil
}

// RoleOf returns the role of the user with ID userID, read fresh from the
// database so a role change applies on the user's next request. It returns
// sql.ErrNoRows if there is no user with that ID.
func (r *UserRepository) RoleOf(ctx context.Context, userID string) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx,
		"SELECT role FROM user WHERE id = ?;", userID,
	).Scan(&role)
	if err != nil {
		return "", err // sql.ErrNoRows when the user does not exist
	}

	return role, nil
}

// userColumns maps the User field names that Edit may change to their
// column names in the user table. A field missing here (like ID or
// CreatedAt) can never be changed.
var userColumns = map[string]string{
	"Email":       "email",
	"Username":    "username",
	"Password":    "password",
	"AvatarURL":   "avatar_url",
	"Bio":         "bio",
	"Role":        "role",
	"TrustedAt":   "trusted_at",
	"TrustLostAt": "trust_lost_at",
	"BannedUntil": "banned_until",
	"DeletedAt":   "deleted_at",
}

// Edit changes the given fields of the user with this username.
// changes maps a User field name to its new value, e.g.
//
//	r.Edit(ctx, "neko", map[string]any{"Bio": "hi", "AvatarURL": "https://..."})
//
// A "Password" value is the raw password (a string); it is hashed here, like
// in Insert. updated_at is set to now. It returns sql.ErrNoRows if there is
// no user with that username.
func (r *UserRepository) Edit(ctx context.Context, username string, changes map[string]any) error {
	if len(changes) == 0 {
		return errors.New("no fields to update")
	}

	fields := make([]string, 0, len(changes))
	for field := range changes {
		if _, ok := userColumns[field]; !ok {
			return fmt.Errorf("field %q cannot be changed", field)
		}
		fields = append(fields, field)
	}
	sort.Strings(fields) // same SQL text for the same set of fields

	// Column names come from userColumns, never from the caller, so building
	// the SET clause with them is safe. The values all go through "?".
	sets := make([]string, 0, len(fields)+1)
	args := make([]any, 0, len(fields)+2)
	for _, field := range fields {
		value := changes[field]
		if field == "Password" {
			raw, ok := value.(string)
			if !ok {
				return errors.New("password must be a string")
			}
			hash, err := model.HashPassword(raw)
			if err != nil {
				return err
			}
			value = hash
		}
		sets = append(sets, userColumns[field]+" = ?")
		args = append(args, value)
	}

	sets = append(sets, "updated_at = ?")
	args = append(args, time.Now().UTC())
	args = append(args, username)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE user SET "+strings.Join(sets, ", ")+" WHERE username = ?;",
		args...,
	)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}

	return tx.Commit()
}

// Insert creates a new user from a username, a raw password and an email.
// The password is hashed before it is stored, and the new user gets a random
// ID, the default role "user", and CreatedAt/UpdatedAt set to now.
// It returns the new user's ID. If the username or email is already taken,
// it fails with an error matching sqlite3.ErrConstraintUnique.
func (r *UserRepository) Insert(ctx context.Context, username string, password string, email string) (string, error) {
	hashPassword, err := model.HashPassword(password)
	if err != nil {
		return "", err
	}

	u := model.NewUser(username, hashPassword, email)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO user (id, email, password, username, avatar_url, bio, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?);`,
		u.ID,
		u.Email,
		u.Password,
		u.Username,
		u.AvatarURL,
		u.Bio,
		u.CreatedAt,
		u.UpdatedAt,
	)
	if err != nil {
		return "", err
	}

	err = tx.Commit()
	if err != nil {
		return "", err
	}

	return u.ID, nil
}

// DeleteExpired permanently deletes every user whose deletion deadline
// (deleted_at, set by ScheduleDeletion) is before today, comparing dates
// only (UTC). Their novels (with everything under them) and reading progress
// are deleted with them by ON DELETE CASCADE, and chapter reviews they
// decided keep the review but lose the reviewer. Meant to run as a periodic
// cleanup job; finding nothing to delete is not an error.
func (r *UserRepository) DeleteExpired(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// deleted_at is stored as text like "2026-12-18 08:00:00+00:00", which
	// sorts after "2026-12-18", so a user whose deadline is today is only
	// deleted from tomorrow on.
	_, err = tx.ExecContext(ctx,
		"DELETE FROM user WHERE deleted_at < date('now');",
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// ScheduleDeletion marks the account of the user with ID userID for
// deletion (AT-DELETE-01) by setting deleted_at to 90 days from now (UTC).
// DeleteExpired deletes it once that date has passed. To cancel, set DeletedAt
// to nil with Edit. It returns sql.ErrNoRows if there is no user with
// that ID.
func (r *UserRepository) ScheduleDeletion(ctx context.Context, userID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE user SET deleted_at = ? WHERE id = ?;",
		time.Now().UTC().AddDate(0, 0, 90), userID,
	)

	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n <= 0 {
		return sql.ErrNoRows
	}

	return tx.Commit()
}

// ComparePassword checks password against the stored hash of the user with
// this email. It returns nil if they match, bcrypt.ErrMismatchedHashAndPassword
// if they do not, and sql.ErrNoRows if there is no user with that email.
func (r *UserRepository) ComparePassword(ctx context.Context, email string, password string) error {
	row := r.db.QueryRowContext(ctx, `
		SELECT password
		FROM user
		WHERE email = ?;
	`, email)

	var hash string
	err := row.Scan(&hash)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return err
	}
	return nil
}
