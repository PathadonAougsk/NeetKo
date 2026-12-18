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
)

// CreateTableUser creates the user table if it does not exist yet.
// It is safe to call on every startup.
func CreateTableUser(ctx context.Context) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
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

// QueryUser looks up the user with the given username and returns it.
// A user waiting to be deleted is still returned, with DeletedAt set; hiding
// them is up to the caller.
// It returns sql.ErrNoRows if there is no user with that username.
func QueryUser(ctx context.Context, username string) (*model.User, error) {
	db := GetDbInstance()

	// List the columns instead of SELECT *, so the order always matches Scan.
	row := db.QueryRowContext(ctx, `
		SELECT id, email, password, username, avatar_url, bio, role,
		       trusted_at, trust_lost_at, banned_until,
		       created_at, updated_at, deleted_at
		FROM user
		WHERE username = ?;
	`, username)

	var u model.User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.Password,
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

// userColumns maps User field names (the keys of model.UserAcceptableEdit) to
// their column names in the user table.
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

// UpdateUser changes the given fields of the user with this username.
// changes maps a User field name to its new value, e.g.
//
//	UpdateUser(ctx, "neko", map[string]any{"Bio": "hi", "AvatarURL": "https://..."})
//
// A "Password" value is the raw password (a string); it is hashed here, like
// in InsertUser. updated_at is set to now. It returns sql.ErrNoRows if there is
// no user with that username.
func UpdateUser(ctx context.Context, username string, changes map[string]any) error {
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

	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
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

// InsertUser creates a new user from a username, a raw password and an email.
// The password is hashed before it is stored, and the new user gets a random
// ID, the default role "user", and CreatedAt/UpdatedAt set to now.
// It fails if the username or email is already taken.
func InsertUser(ctx context.Context, username string, password string, email string) error {
	hashPassword, err := model.HashPassword(password)
	if err != nil {
		return err
	}

	u := model.NewUser(username, hashPassword, email)

	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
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
		return err
	}

	return tx.Commit()
}

// DeleteUsers permanently deletes every user whose deletion deadline
// (deleted_at, set by ScheduleUserDeletion) is before today, comparing dates
// only (UTC). Their novels (with everything under them) and reading progress
// are deleted with them by ON DELETE CASCADE, and chapter reviews they decided
// keep the review but lose the reviewer. Meant to run as a periodic cleanup job; finding nothing to delete
// is not an error.
func DeleteUsers(ctx context.Context) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Only delete based on date not time.
	_, err = tx.ExecContext(ctx,
		"DELETE FROM user WHERE deleted_at < date('now');",
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// ScheduleUserDeletion marks the account of the user with ID userID for
// deletion (AT-DELETE-01) by setting deleted_at to 90 days from now (UTC).
// DeleteUsers deletes it once that date has passed. To cancel, set DeletedAt
// to nil with UpdateUser. It returns sql.ErrNoRows if there is no user with
// that ID.
func ScheduleUserDeletion(ctx context.Context, userID string) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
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
