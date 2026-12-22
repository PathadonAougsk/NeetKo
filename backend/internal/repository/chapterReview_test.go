package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"neetneko/backend/internal/model"
)

// pendingIDs returns the IDs of all pending reviews.
func pendingIDs(t *testing.T) map[int64]bool {
	t.Helper()
	list, err := chapterReviews.QueryByStatus(context.Background(), "pending")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[int64]bool{}
	for _, r := range list {
		ids[r.ID] = true
	}
	return ids
}

func TestChapterReviewSubmit(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	chapterID := newChapter(t, novelID, 1)

	reviewID, err := chapterReviews.Insert(ctx, chapterID)
	if err != nil {
		t.Fatal(err)
	}
	if !pendingIDs(t)[reviewID] {
		t.Error("new review not in the pending queue")
	}
	if c, _ := chapters.Query(ctx, novelID, 1); c.State != "submitted" {
		t.Errorf("chapter state = %q, want submitted", c.State)
	}

	// Already submitted: can't submit again.
	if _, err := chapterReviews.Insert(ctx, chapterID); !errors.Is(err, ErrChapterNotDraft) {
		t.Errorf("resubmit err = %v, want ErrChapterNotDraft", err)
	}
	if _, err := chapterReviews.Insert(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown chapter err = %v, want sql.ErrNoRows", err)
	}
}

func TestChapterReviewDecide(t *testing.T) {
	ctx := context.Background()
	reviewer := newUser(t)
	novelID := newNovel(t, newUser(t))

	cases := []struct {
		name      string
		status    model.ReviewStatus
		publishAt bool
		wantState model.ChapterState
	}{
		{"approved", model.ReviewApproved, false, model.ChapterPublished},
		{"approved with date", model.ReviewApproved, true, model.ChapterScheduled},
		{"rejected", model.ReviewRejected, false, model.ChapterDraft},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			episode := i + 1
			chapterID := newChapter(t, novelID, episode)
			if tc.publishAt {
				chapters.Edit(ctx, novelID, episode, map[string]any{"PublishAt": time.Now().UTC().AddDate(0, 0, 1)})
			}
			reviewID, err := chapterReviews.Insert(ctx, chapterID)
			if err != nil {
				t.Fatal(err)
			}

			if err := chapterReviews.Edit(ctx, reviewID, tc.status, reviewer, "ok"); err != nil {
				t.Fatal(err)
			}
			if c, _ := chapters.Query(ctx, novelID, episode); c.State != tc.wantState {
				t.Errorf("chapter state = %q, want %q", c.State, tc.wantState)
			}

			// Deciding twice is refused.
			if err := chapterReviews.Edit(ctx, reviewID, tc.status, reviewer, ""); !errors.Is(err, sql.ErrNoRows) {
				t.Errorf("second decision err = %v, want sql.ErrNoRows", err)
			}
		})
	}
}

func TestChapterReviewBadStatus(t *testing.T) {
	err := chapterReviews.Edit(context.Background(), 1, model.ReviewPending, "x", "")
	if !errors.Is(err, ErrBadReviewStatus) {
		t.Errorf("err = %v, want ErrBadReviewStatus", err)
	}
}

func TestChapterReviewDelete(t *testing.T) {
	ctx := context.Background()
	chapterID := newChapter(t, newNovel(t, newUser(t)), 1)
	reviewID, _ := chapterReviews.Insert(ctx, chapterID)

	if err := chapterReviews.Delete(ctx, reviewID); err != nil {
		t.Fatal(err)
	}
	if err := chapterReviews.Delete(ctx, reviewID); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("second delete err = %v, want sql.ErrNoRows", err)
	}
}

func TestChapterReviewQueryById(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	chapterID := newChapter(t, novelID, 1)

	reviewID, err := chapterReviews.Insert(ctx, chapterID)
	if err != nil {
		t.Fatal(err)
	}

	c, err := chapterReviews.QueryById(ctx, reviewID)
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != chapterID || c.NovelID != novelID || c.Episode != 1 || c.State != model.ChapterSubmitted {
		t.Errorf("got %+v, want chapter %s of novel %s, episode 1, submitted", c, chapterID, novelID)
	}

	if _, err := chapterReviews.QueryById(ctx, 999999); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown review err = %v, want sql.ErrNoRows", err)
	}
}

// findReview returns the review with ID reviewID, looked up among the
// reviews with the given status.
func findReview(t *testing.T, status string, reviewID int64) model.ChapterReview {
	t.Helper()
	list, err := chapterReviews.QueryByStatus(context.Background(), status)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range list {
		if r.ID == reviewID {
			return r
		}
	}
	t.Fatalf("review %d not among %s reviews", reviewID, status)
	return model.ChapterReview{}
}

func TestChapterReviewEditComment(t *testing.T) {
	ctx := context.Background()
	novelID := newNovel(t, newUser(t))
	chapterID := newChapter(t, novelID, 1)
	reviewID, err := chapterReviews.Insert(ctx, chapterID)
	if err != nil {
		t.Fatal(err)
	}

	editor := newUser(t)

	// Pending: refused, the comment comes with the decision.
	if err := chapterReviews.EditComment(ctx, reviewID, editor, "early"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("pending err = %v, want sql.ErrNoRows", err)
	}

	if err := chapterReviews.Edit(ctx, reviewID, model.ReviewRejected, newUser(t), "fix typos"); err != nil {
		t.Fatal(err)
	}
	if err := chapterReviews.EditComment(ctx, reviewID, editor, "fix typos in the intro"); err != nil {
		t.Fatal(err)
	}
	got := findReview(t, "rejected", reviewID)
	if got.Comment != "fix typos in the intro" {
		t.Errorf("comment = %q, want %q", got.Comment, "fix typos in the intro")
	}
	// The editor becomes the reviewer.
	if got.ReviewerID == nil || *got.ReviewerID != editor {
		t.Errorf("reviewer = %v, want %q", got.ReviewerID, editor)
	}
	// The chapter's state is left alone.
	if c, _ := chapters.Query(ctx, novelID, 1); c.State != model.ChapterDraft {
		t.Errorf("chapter state = %q, want draft", c.State)
	}

	if err := chapterReviews.EditComment(ctx, 999999, editor, "x"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown review err = %v, want sql.ErrNoRows", err)
	}
}
