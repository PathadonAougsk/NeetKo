package repository

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"strings"
	"testing"
	"time"
)

func TestNovelInsertAndGetById(t *testing.T) {
	ctx := context.Background()
	author := newUser(t)
	id := newNovel(t, author)

	n, err := novels.GetById(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if n.AuthorID != author || n.ReviewStatus != "draft" || n.Hidden {
		t.Errorf("unexpected novel: %+v", n)
	}

	if _, err := novels.GetById(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("GetById(missing) err = %v, want sql.ErrNoRows", err)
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

func TestNovelEdit(t *testing.T) {
	ctx := context.Background()
	id := newNovel(t, newUser(t))

	if _, err := novels.Edit(ctx, id, map[string]any{"Hidden": true, "Description": "new"}); err != nil {
		t.Fatal(err)
	}
	n, _ := novels.GetById(ctx, id)
	if !n.Hidden || n.Description != "new" {
		t.Errorf("update not applied: %+v", n)
	}

	if _, err := novels.Edit(ctx, id, map[string]any{"AuthorID": "x"}); err == nil {
		t.Error("updating AuthorID should be refused")
	}
	if _, err := novels.Edit(ctx, "missing", map[string]any{"Hidden": true}); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown novel err = %v, want sql.ErrNoRows", err)
	}
}

func TestNovelDeletion(t *testing.T) {
	ctx := context.Background()
	id := newNovel(t, newUser(t))
	chapterID := newChapter(t, id, 1)

	if _, err := novels.ScheduleDeletion(ctx, id); err != nil {
		t.Fatal(err)
	}
	novels.DeleteExpired(ctx)
	if _, err := novels.GetById(ctx, id); err != nil {
		t.Fatalf("novel removed before deadline: %v", err)
	}

	novels.Edit(ctx, id, map[string]any{"DeletedAt": time.Now().UTC().AddDate(0, 0, -2)})
	if err := novels.DeleteExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := novels.GetById(ctx, id); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("novel still there after DeleteExpired, err = %v", err)
	}

	// Its chapter should be gone too (ON DELETE CASCADE).
	var count int
	testDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM chapter WHERE id = ?", chapterID).Scan(&count)
	if count != 0 {
		t.Error("chapter not deleted with its novel")
	}
}

func TestNovelGetByTitle(t *testing.T) {
	ctx := context.Background()
	author := newUser(t)
	word := uniq("Dragon")
	match, _ := novels.Insert(ctx, author, "The "+word+" Saga", "", "")
	hidden, _ := novels.Insert(ctx, author, "Hidden "+word, "", "")
	novels.Edit(ctx, hidden, map[string]any{"Hidden": true})
	for _, status := range []model.ReviewStatus{model.ReviewDraft, model.ReviewPending, model.ReviewRejected} {
		id, _ := novels.Insert(ctx, author, string(status)+" "+word, "", "")
		novels.Edit(ctx, id, map[string]any{"ReviewStatus": status})
	}
	deleted, _ := novels.Insert(ctx, author, "Deleted "+word, "", "")
	novels.ScheduleDeletion(ctx, deleted)
	literal, _ := novels.Insert(ctx, author, uniq("100%_done"), "", "")
	for _, id := range []string{match, hidden, deleted, literal} {
		novels.Edit(ctx, id, map[string]any{"ReviewStatus": model.ReviewApproved})
	}

	got, err := novels.GetByTitle(ctx, strings.ToLower(word), 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != match {
		t.Errorf("GetByTitle(%q) = %+v, want only %s", word, got, match)
	}

	// % and _ match themselves, not any text.
	got, _ = novels.GetByTitle(ctx, "100%_done", 50)
	if len(got) != 1 || got[0].ID != literal {
		t.Errorf("GetByTitle(100%%_done) = %+v, want only %s", got, literal)
	}
	if got, _ := novels.GetByTitle(ctx, "100%xdone", 50); len(got) != 0 {
		t.Errorf("%% matched as a wildcard: %+v", got)
	}

	if got, _ := novels.GetByTitle(ctx, uniq("nothing"), 50); got == nil || len(got) != 0 {
		t.Errorf("no match should give an empty slice, got %#v", got)
	}
}

func TestNovelGetByTag(t *testing.T) {
	ctx := context.Background()
	author := newUser(t)
	fantasy, err := tags.Insert(ctx, uniq("fantasy"), false)
	if err != nil {
		t.Fatal(err)
	}
	romance, err := tags.Insert(ctx, uniq("romance"), false)
	if err != nil {
		t.Fatal(err)
	}

	both := newNovel(t, author)
	onlyFantasy := newNovel(t, author)
	hidden := newNovel(t, author)
	novelTags.Insert(ctx, both, *fantasy)
	novelTags.Insert(ctx, both, *romance)
	novelTags.Insert(ctx, onlyFantasy, *fantasy)
	novelTags.Insert(ctx, hidden, *fantasy)
	novels.Edit(ctx, hidden, map[string]any{"Hidden": true})
	for _, id := range []string{both, onlyFantasy, hidden} {
		novels.Edit(ctx, id, map[string]any{"ReviewStatus": model.ReviewApproved})
	}
	for _, status := range []model.ReviewStatus{model.ReviewDraft, model.ReviewPending, model.ReviewRejected} {
		id := newNovel(t, author)
		novelTags.Insert(ctx, id, *fantasy)
		novels.Edit(ctx, id, map[string]any{"ReviewStatus": status})
	}

	ids := func(list []model.Novel) map[string]bool {
		m := map[string]bool{}
		for _, n := range list {
			m[n.ID] = true
		}
		return m
	}

	got, err := novels.GetByTag(ctx, []int64{*fantasy}, 50)
	if err != nil {
		t.Fatal(err)
	}
	if g := ids(got); len(g) != 2 || !g[both] || !g[onlyFantasy] {
		t.Errorf("GetByTag(fantasy) = %v, want %s and %s", g, both, onlyFantasy)
	}

	// Every tag must match; a repeated ID does not break that.
	got, _ = novels.GetByTag(ctx, []int64{*fantasy, *romance, *romance}, 50)
	if len(got) != 1 || got[0].ID != both {
		t.Errorf("GetByTag(fantasy, romance) = %+v, want only %s", got, both)
	}

	if _, err := novels.GetByTag(ctx, nil, 50); err == nil {
		t.Error("expected error for no tags")
	}
}
