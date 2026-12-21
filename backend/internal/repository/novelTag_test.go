package repository

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
)

func TestNovelTagInsertAndQuery(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	b, _ := tags.Insert(ctx, uniq("b-tag"), false)
	a, _ := tags.Insert(ctx, uniq("a-tag"), false)

	novelTags.Insert(ctx, novelID, *b)
	novelTags.Insert(ctx, novelID, *a)
	if err := novelTags.Insert(ctx, novelID, *a); err != nil {
		t.Errorf("adding a tag twice should be a no-op, got %v", err)
	}

	got, err := novelTags.QueryTagsOfNovel(ctx, novelID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != *a || got[1].ID != *b {
		t.Errorf("expected [a-tag, b-tag] sorted by title, got %+v", got)
	}

	if err := novelTags.Insert(ctx, "missing", *a); err == nil {
		t.Error("expected foreign key error for unknown novel")
	}
}

func TestNovelTagFilter(t *testing.T) {
	ctx := context.Background()
	author := newUser(t)
	both := newNovel(t, author)
	onlyA := newNovel(t, author)
	a, _ := tags.Insert(ctx, uniq("tag"), false)
	b, _ := tags.Insert(ctx, uniq("tag"), false)

	novelTags.Insert(ctx, both, *a)
	novelTags.Insert(ctx, both, *b)
	novelTags.Insert(ctx, onlyA, *a)

	ids, err := novelTags.QueryNovelIDsWithTags(ctx, []int64{*a, *b, *a}) // duplicate on purpose
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids, []string{both}) {
		t.Errorf("novels with both tags = %v, want [%s]", ids, both)
	}

	ids, _ = novelTags.QueryNovelIDsWithTags(ctx, []int64{*a})
	if len(ids) != 2 {
		t.Errorf("novels with tag a = %v, want 2", ids)
	}

	if _, err := novelTags.QueryNovelIDsWithTags(ctx, nil); err == nil {
		t.Error("expected error for empty tag list")
	}
}

func TestNovelTagDelete(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	tagID, _ := tags.Insert(ctx, uniq("tag"), false)
	novelTags.Insert(ctx, novelID, *tagID)

	if err := novelTags.Delete(ctx, novelID, *tagID); err != nil {
		t.Fatal(err)
	}
	if err := novelTags.Delete(ctx, novelID, *tagID); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("second delete err = %v, want sql.ErrNoRows", err)
	}
}

func TestNovelTagCascadeOnTagDelete(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	tagID, _ := tags.Insert(ctx, uniq("tag"), false)
	novelTags.Insert(ctx, novelID, *tagID)

	tags.Delete(ctx, *tagID)
	if got, _ := novelTags.QueryTagsOfNovel(ctx, novelID); len(got) != 0 {
		t.Errorf("tag still on novel after tag was deleted: %+v", got)
	}
}
