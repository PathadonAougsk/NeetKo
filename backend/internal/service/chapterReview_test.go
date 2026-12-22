package service_test

import (
	"context"
	"errors"
	"neetneko/backend/internal/model"
	"neetneko/backend/internal/service"
	"testing"
)

// newSubmittedChapter makes an author, a novel and episode 1 of it, sends
// the episode to review and returns the novel's ID and the review's ID.
// name must be unique across tests.
func newSubmittedChapter(t *testing.T, name string) (string, int64) {
	t.Helper()
	ctx := context.Background()

	authorID, err := UserService.Register(ctx, name, "12345678", name+"@gmail.com")
	if err != nil {
		t.Fatal(err)
	}
	novelID, err := NovelRepo.Insert(ctx, authorID, name+" novel", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ChapterRepo.Insert(ctx, novelID, 1, "One", "contents"); err != nil {
		t.Fatal(err)
	}
	reviewID, err := ChapterReviewService.Submit(ctx, authorID, novelID, 1)
	if err != nil {
		t.Fatal(err)
	}
	return novelID, reviewID
}

func chapterState(t *testing.T, novelID string) model.ChapterState {
	t.Helper()
	c, err := ChapterRepo.Query(context.Background(), novelID, 1)
	if err != nil {
		t.Fatal(err)
	}
	return c.State
}

func TestDeleteReviewNotExist(t *testing.T) {
	err := ChapterReviewService.Delete(context.Background(), 999999)
	if !errors.Is(err, service.ErrReviewNotExist) {
		t.Errorf("err = %v, want ErrReviewNotExist", err)
	}
}

func TestDeletePendingReviewResetsChapterToDraft(t *testing.T) {
	ctx := context.Background()
	novelID, reviewID := newSubmittedChapter(t, "DelPendingAuthor")
	if s := chapterState(t, novelID); s != model.ChapterSubmitted {
		t.Fatalf("state before delete = %q, want submitted", s)
	}

	if err := ChapterReviewService.Delete(ctx, reviewID); err != nil {
		t.Fatal(err)
	}
	if s := chapterState(t, novelID); s != model.ChapterDraft {
		t.Errorf("state = %q, want draft", s)
	}

	err := ChapterReviewService.Delete(ctx, reviewID)
	if !errors.Is(err, service.ErrReviewNotExist) {
		t.Errorf("deleted twice: err = %v, want ErrReviewNotExist", err)
	}
}

func TestDeleteDecidedReviewKeepsChapterState(t *testing.T) {
	ctx := context.Background()
	novelID, reviewID := newSubmittedChapter(t, "DelDecidedAuthor")
	modID, err := UserService.Register(ctx, "DelDecidedMod", "12345678", "deldecidedmod@gmail.com")
	if err != nil {
		t.Fatal(err)
	}

	if err := ChapterReviewService.Decide(ctx, modID, reviewID, model.ReviewApproved, "ok"); err != nil {
		t.Fatal(err)
	}
	if s := chapterState(t, novelID); s != model.ChapterPublished {
		t.Fatalf("state after approve = %q, want published", s)
	}

	if err := ChapterReviewService.Delete(ctx, reviewID); err != nil {
		t.Fatal(err)
	}
	if s := chapterState(t, novelID); s != model.ChapterPublished {
		t.Errorf("state = %q, want published", s)
	}
}

func TestEditReviewComment(t *testing.T) {
	ctx := context.Background()
	_, reviewID := newSubmittedChapter(t, "EditCommentAuthor")
	editorID, err := UserService.Register(ctx, "EditCommentEditor", "12345678", "editcommenteditor@gmail.com")
	if err != nil {
		t.Fatal(err)
	}

	err = ChapterReviewService.EditComment(ctx, reviewID, editorID, "early")
	if !errors.Is(err, service.ErrReviewNotDecided) {
		t.Errorf("pending: err = %v, want ErrReviewNotDecided", err)
	}

	modID, err := UserService.Register(ctx, "EditCommentMod", "12345678", "editcommentmod@gmail.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := ChapterReviewService.Decide(ctx, modID, reviewID, model.ReviewApproved, "ok"); err != nil {
		t.Fatal(err)
	}
	if err := ChapterReviewService.EditComment(ctx, reviewID, editorID, "great chapter"); err != nil {
		t.Fatal(err)
	}
	approved, err := ChapterReviewService.GetByStatus(ctx, model.ReviewApproved)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range approved {
		if r.ID == reviewID {
			found = true
			if r.Comment != "great chapter" {
				t.Errorf("comment = %q, want %q", r.Comment, "great chapter")
			}
			if r.ReviewerID == nil || *r.ReviewerID != editorID {
				t.Errorf("reviewer = %v, want %q", r.ReviewerID, editorID)
			}
		}
	}
	if !found {
		t.Errorf("review %d not among approved reviews", reviewID)
	}

	err = ChapterReviewService.EditComment(ctx, 999999, editorID, "x")
	if !errors.Is(err, service.ErrReviewNotDecided) {
		t.Errorf("unknown review: err = %v, want ErrReviewNotDecided", err)
	}
}
