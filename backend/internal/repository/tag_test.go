package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"neetneko/backend/internal/model"
)

// findTag returns the tag with ID id from QueryAll, or nil.
func findTag(t *testing.T, id int64) *model.Tag {
	t.Helper()
	all, err := tags.QueryAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range all {
		if tag.ID == id {
			return &tag
		}
	}
	return nil
}

func TestTagInsertAndQueryAll(t *testing.T) {
	ctx := context.Background()
	id, err := tags.Insert(ctx, "Fantasy", true)
	if err != nil {
		t.Fatal(err)
	}
	if got := findTag(t, *id); got == nil || got.Title != "Fantasy" || !got.NSFW {
		t.Errorf("tag not stored as inserted: %+v", got)
	}

	if _, err := tags.Insert(ctx, "Fantasy", false); err == nil {
		t.Error("expected error for duplicate title")
	}
}

func TestTagUpdate(t *testing.T) {
	ctx := context.Background()
	id, _ := tags.Insert(ctx, uniq("tag"), false)

	if err := tags.Update(ctx, *id, map[string]any{"Title": "Renamed", "NSFW": true}); err != nil {
		t.Fatal(err)
	}
	if got := findTag(t, *id); got == nil || got.Title != "Renamed" || !got.NSFW {
		t.Errorf("update not applied: %+v", got)
	}

	if err := tags.Update(ctx, *id, map[string]any{"ID": 5}); err == nil {
		t.Error("updating ID should be refused")
	}
	if err := tags.Update(ctx, -1, map[string]any{"Title": "x"}); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown tag err = %v, want sql.ErrNoRows", err)
	}
}

func TestTagDelete(t *testing.T) {
	ctx := context.Background()
	id, _ := tags.Insert(ctx, uniq("tag"), false)

	if err := tags.Delete(ctx, *id); err != nil {
		t.Fatal(err)
	}
	if findTag(t, *id) != nil {
		t.Error("tag still listed after Delete")
	}
	if err := tags.Delete(ctx, *id); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("second delete err = %v, want sql.ErrNoRows", err)
	}
}
