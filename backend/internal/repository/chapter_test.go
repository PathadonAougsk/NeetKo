package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestChapterInsertAndQuery(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	id := newChapter(t, novelID, 1)

	c, err := chapters.Query(ctx, novelID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != id || c.State != "draft" || c.Contents != "contents" {
		t.Errorf("unexpected chapter: %+v", c)
	}

	if _, err := chapters.Query(ctx, novelID, 99); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Query(missing episode) err = %v, want sql.ErrNoRows", err)
	}
}

func TestChapterDuplicateEpisode(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	newChapter(t, novelID, 1)
	if _, err := chapters.Insert(ctx, novelID, 1, "again", ""); err == nil {
		t.Error("expected error for duplicate episode")
	}
}

func TestChapterQueryByNovel(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	newChapter(t, novelID, 3)
	newChapter(t, novelID, 1)
	newChapter(t, novelID, 2)

	list, err := chapters.QueryByNovel(ctx, novelID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || list[0].Episode != 1 || list[2].Episode != 3 {
		t.Errorf("expected episodes 1,2,3 in order, got %+v", list)
	}

	empty, err := chapters.QueryByNovel(ctx, "missing")
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("expected empty non-nil slice, got %v, %v", empty, err)
	}
}

func TestChapterUpdate(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	newChapter(t, novelID, 1)
	newChapter(t, novelID, 2)

	if err := chapters.Update(ctx, novelID, 1, map[string]any{"Title": "Renamed", "Episode": 5}); err != nil {
		t.Fatal(err)
	}
	if c, err := chapters.Query(ctx, novelID, 5); err != nil || c.Title != "Renamed" {
		t.Errorf("update not applied: %+v, %v", c, err)
	}

	if err := chapters.Update(ctx, novelID, 5, map[string]any{"Episode": 2}); err == nil {
		t.Error("moving onto an existing episode should fail")
	}
	if err := chapters.Update(ctx, novelID, 99, map[string]any{"Title": "x"}); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown chapter err = %v, want sql.ErrNoRows", err)
	}
}

func TestChapterDelete(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	newChapter(t, novelID, 1)

	if err := chapters.Delete(ctx, novelID, 1); err != nil {
		t.Fatal(err)
	}
	if err := chapters.Delete(ctx, novelID, 1); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("second delete err = %v, want sql.ErrNoRows", err)
	}
}
