package service_test

import (
	"context"
	"errors"
	"testing"

	"neetneko/backend/internal/service"
)

func TestSetCover(t *testing.T) {
	ctx := context.Background()
	novels := service.NewNovelService(NovelRepo)

	authorID, err := UserService.Register(ctx, "CoverAuthor", "12345678", "coverauthor@gmail.com")
	if err != nil {
		t.Fatal(err)
	}
	novelID, err := NovelRepo.Insert(ctx, authorID, "Cover novel", "desc", "")
	if err != nil {
		t.Fatal(err)
	}

	if err := novels.SetCover(ctx, authorID, novelID, "cover.png?v=1"); err != nil {
		t.Fatal(err)
	}
	if err := novels.SetCover(ctx, "someone-else", novelID, "evil.png"); !errors.Is(err, service.ErrDontHavePermission) {
		t.Errorf("not the author: err = %v, want ErrDontHavePermission", err)
	}
	if err := novels.SetCover(ctx, authorID, "no-such-novel", "cover.png"); !errors.Is(err, service.ErrNovelNotExist) {
		t.Errorf("unknown novel: err = %v, want ErrNovelNotExist", err)
	}

	// Only the author's cover may have been saved, and nothing else changed.
	n, err := NovelRepo.GetById(ctx, novelID)
	if err != nil {
		t.Fatal(err)
	}
	if n.CoverURL != "cover.png?v=1" || n.Title != "Cover novel" {
		t.Errorf("cover = %q, title = %q", n.CoverURL, n.Title)
	}
}
