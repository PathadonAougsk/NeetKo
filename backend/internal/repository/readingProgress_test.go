package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestReadingProgress(t *testing.T) {
	ctx := context.Background()
	reader := newUser(t)
	novelID := newNovel(t, newUser(t))
	ch1 := newChapter(t, novelID, 1)
	ch2 := newChapter(t, novelID, 2)

	if err := readingProgress.Insert(ctx, reader, novelID, ch1); err != nil {
		t.Fatal(err)
	}
	if err := readingProgress.Insert(ctx, reader, novelID, ch2); err == nil {
		t.Error("second Insert for the same user and novel should fail")
	}

	if err := readingProgress.Update(ctx, reader, novelID, map[string]any{"ChapterID": ch2}); err != nil {
		t.Fatal(err)
	}
	list, err := readingProgress.QueryByUser(ctx, reader)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ChapterID != ch2 {
		t.Errorf("expected one row pointing at chapter 2, got %+v", list)
	}

	if err := readingProgress.Update(ctx, reader, novelID, map[string]any{"NovelID": "x"}); err == nil {
		t.Error("updating NovelID should be refused")
	}

	if err := readingProgress.Delete(ctx, reader, novelID); err != nil {
		t.Fatal(err)
	}
	if err := readingProgress.Delete(ctx, reader, novelID); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("second delete err = %v, want sql.ErrNoRows", err)
	}
}

func TestReadingProgressUnknownChapter(t *testing.T) {
	ctx := context.Background()
	err := readingProgress.Insert(ctx, newUser(t), newNovel(t, newUser(t)), "missing")
	if err == nil {
		t.Error("expected foreign key error for unknown chapter")
	}
}

func TestReadingProgressEmpty(t *testing.T) {
	list, err := readingProgress.QueryByUser(context.Background(), "nobody")
	if err != nil || list == nil || len(list) != 0 {
		t.Errorf("expected empty non-nil slice, got %v, %v", list, err)
	}
}
