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
				chapters.Update(ctx, novelID, episode, map[string]any{"PublishAt": time.Now().UTC().AddDate(0, 0, 1)})
			}
			reviewID, err := chapterReviews.Insert(ctx, chapterID)
			if err != nil {
				t.Fatal(err)
			}

			if err := chapterReviews.Update(ctx, reviewID, tc.status, reviewer, "ok"); err != nil {
				t.Fatal(err)
			}
			if c, _ := chapters.Query(ctx, novelID, episode); c.State != tc.wantState {
				t.Errorf("chapter state = %q, want %q", c.State, tc.wantState)
			}

			// Deciding twice is refused.
			if err := chapterReviews.Update(ctx, reviewID, tc.status, reviewer, ""); !errors.Is(err, sql.ErrNoRows) {
				t.Errorf("second decision err = %v, want sql.ErrNoRows", err)
			}
		})
	}
}

func TestChapterReviewBadStatus(t *testing.T) {
	err := chapterReviews.Update(context.Background(), 1, model.ReviewPending, "x", "")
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
