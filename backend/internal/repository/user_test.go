package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func TestUserInsertAndGet(t *testing.T) {
	ctx := context.Background()
	id, err := users.Insert(ctx, "probe", "12345678", "probe@gmail.com")
	if err != nil {
		t.Fatal(err)
	}

	if u, err := users.GetByUUID(ctx, id); err != nil || u.Username != "probe" {
		t.Errorf("GetByUUID: %+v, %v", u, err)
	}
	if u, err := users.GetByUsername(ctx, "probe"); err != nil || u.ID != id {
		t.Errorf("GetByUsername: %+v, %v", u, err)
	}
	if u, err := users.GetByEmail(ctx, "probe@gmail.com"); err != nil || u.ID != id {
		t.Errorf("GetByEmail: %+v, %v", u, err)
	}

	if _, err := users.GetByUUID(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("GetByUUID(missing) err = %v, want sql.ErrNoRows", err)
	}
}

func TestUserRoleOf(t *testing.T) {
	ctx := context.Background()
	id, err := users.Insert(ctx, "roleuser", "12345678", "role@gmail.com")
	if err != nil {
		t.Fatal(err)
	}

	if role, err := users.RoleOf(ctx, id); err != nil || role != "user" {
		t.Errorf("RoleOf(new user) = %q, %v, want \"user\"", role, err)
	}

	if err := users.Edit(ctx, "roleuser", map[string]any{"Role": "moderator"}); err != nil {
		t.Fatal(err)
	}
	if role, err := users.RoleOf(ctx, id); err != nil || role != "moderator" {
		t.Errorf("RoleOf(after promote) = %q, %v, want \"moderator\"", role, err)
	}

	if _, err := users.RoleOf(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("RoleOf(missing) err = %v, want sql.ErrNoRows", err)
	}
}

func TestUserComparePassword(t *testing.T) {
	ctx := context.Background()
	users.Insert(ctx, "pwuser", "right-pass", "pw@gmail.com")

	if err := users.ComparePassword(ctx, "pw@gmail.com", "right-pass"); err != nil {
		t.Errorf("right password: %v", err)
	}
	if err := users.ComparePassword(ctx, "pw@gmail.com", "wrong"); err == nil {
		t.Error("wrong password: expected error")
	}
}

func TestUserUpdate(t *testing.T) {
	ctx := context.Background()
	id := newUser(t)
	u, _ := users.GetByUUID(ctx, id)

	if err := users.Edit(ctx, u.Username, map[string]any{"Bio": "hello"}); err != nil {
		t.Fatal(err)
	}
	u, _ = users.GetByUUID(ctx, id)
	if u.Bio != "hello" {
		t.Errorf("Bio = %q, want hello", u.Bio)
	}

	if err := users.Edit(ctx, u.Username, map[string]any{"ID": "x"}); err == nil {
		t.Error("updating ID should be refused")
	}
	if err := users.Edit(ctx, "nobody", map[string]any{"Bio": "x"}); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown user err = %v, want sql.ErrNoRows", err)
	}
}

func TestUserDeletion(t *testing.T) {
	ctx := context.Background()
	id := newUser(t)

	if err := users.ScheduleDeletion(ctx, id); err != nil {
		t.Fatal(err)
	}
	u, _ := users.GetByUUID(ctx, id)
	if u.DeletedAt == nil {
		t.Fatal("DeletedAt not set after ScheduleDeletion")
	}

	// Not yet expired: DeleteExpired keeps the user.
	users.DeleteExpired(ctx)
	if _, err := users.GetByUUID(ctx, id); err != nil {
		t.Fatalf("user removed before deadline: %v", err)
	}

	// Push the deadline into the past: now it goes.
	users.Edit(ctx, u.Username, map[string]any{"DeletedAt": time.Now().UTC().AddDate(0, 0, -2)})
	if err := users.DeleteExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := users.GetByUUID(ctx, id); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("user still there after DeleteExpired, err = %v", err)
	}
}
