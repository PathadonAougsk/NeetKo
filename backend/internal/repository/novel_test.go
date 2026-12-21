package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func TestNovelInsertAndQuery(t *testing.T) {
	ctx := context.Background()
	author := newUser(t)
	id := newNovel(t, author)

	n, err := novels.Query(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if n.AuthorID != author || n.ReviewStatus != "pending" || n.Hidden {
		t.Errorf("unexpected novel: %+v", n)
	}

	if _, err := novels.Query(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Query(missing) err = %v, want sql.ErrNoRows", err)
	}
}

func TestNovelDuplicateTitle(t *testing.T) {
	ctx := context.Background()
	author := newUser(t)
	novels.Insert(ctx, author, "Same Title", "", "")
	if _, err := novels.Insert(ctx, author, "Same Title", "", ""); err == nil {
		t.Error("expected error for duplicate title")
	}
}

func TestNovelInsertUnknownAuthor(t *testing.T) {
	if _, err := novels.Insert(context.Background(), "no-such-user", uniq("novel"), "", ""); err == nil {
		t.Error("expected foreign key error for unknown author")
	}
}

func TestNovelUpdate(t *testing.T) {
	ctx := context.Background()
	id := newNovel(t, newUser(t))

	if err := novels.Update(ctx, id, map[string]any{"Hidden": true, "Description": "new"}); err != nil {
		t.Fatal(err)
	}
	n, _ := novels.Query(ctx, id)
	if !n.Hidden || n.Description != "new" {
		t.Errorf("update not applied: %+v", n)
	}

	if err := novels.Update(ctx, id, map[string]any{"AuthorID": "x"}); err == nil {
		t.Error("updating AuthorID should be refused")
	}
	if err := novels.Update(ctx, "missing", map[string]any{"Hidden": true}); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown novel err = %v, want sql.ErrNoRows", err)
	}
}

func TestNovelDeletion(t *testing.T) {
	ctx := context.Background()
	id := newNovel(t, newUser(t))
	chapterID := newChapter(t, id, 1)

	if err := novels.ScheduleDeletion(ctx, id); err != nil {
		t.Fatal(err)
	}
	novels.DeleteExpired(ctx)
	if _, err := novels.Query(ctx, id); err != nil {
		t.Fatalf("novel removed before deadline: %v", err)
	}

	novels.Update(ctx, id, map[string]any{"DeletedAt": time.Now().UTC().AddDate(0, 0, -2)})
	if err := novels.DeleteExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := novels.Query(ctx, id); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("novel still there after DeleteExpired, err = %v", err)
	}

	// Its chapter should be gone too (ON DELETE CASCADE).
	var count int
	testDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM chapter WHERE id = ?", chapterID).Scan(&count)
	if count != 0 {
		t.Error("chapter not deleted with its novel")
	}
}
