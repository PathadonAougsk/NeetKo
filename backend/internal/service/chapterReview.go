package service

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"neetneko/backend/internal/repository"
)

// ChapterReviewService handles sending chapters to review and the
// moderators' decisions on them.
type ChapterReviewService struct {
	review  *repository.ChapterReviewRepository
	chapter *repository.ChapterRepository
	novel   *repository.NovelRepository
}

var (
	ErrChapterNotDraft   = errors.New("Only a draft chapter can be sent to review!")
	ErrReviewNotPending  = errors.New("This review doesn't exist or is already decided!")
	ErrReviewNotExist    = errors.New("This review doesn't exist!")
	ErrReviewNotDecided  = errors.New("This review doesn't exist or isn't decided yet!")
	ErrBadReviewDecision = errors.New("A decision must be approved or rejected!")
	ErrBadReviewStatus   = errors.New("Status must be pending, approved or rejected!")
)

func NewChapterReviewService(review *repository.ChapterReviewRepository, chapter *repository.ChapterRepository, novel *repository.NovelRepository) *ChapterReviewService {
	return &ChapterReviewService{review: review, chapter: chapter, novel: novel}
}

// Submit sends a draft chapter to review: the chapter becomes submitted and
// a pending review holds a copy of its contents. Only the novel's author may
// do this. It returns the new review's ID.
func (s *ChapterReviewService) Submit(ctx context.Context, userID, novelID string, episode int) (int64, error) {
	if err := checkAuthor(ctx, s.novel, userID, novelID); err != nil {
		return 0, err
	}

	chapter, err := s.chapter.Query(ctx, novelID, episode)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return 0, ErrChapterNotExist
	case err != nil:
		return 0, err
	}

	id, err := s.review.Insert(ctx, chapter.ID)
	switch {
	case errors.Is(err, repository.ErrChapterNotDraft):
		return 0, ErrChapterNotDraft
	case errors.Is(err, sql.ErrNoRows):
		return 0, ErrChapterNotExist // deleted in the meantime
	case err != nil:
		return 0, err
	}
	return id, nil
}

// GetByStatus lists the reviews with the given status, oldest first. An
// empty status means pending, the moderators' queue.
func (s *ChapterReviewService) GetByStatus(ctx context.Context, status model.ReviewStatus) ([]model.ChapterReview, error) {
	if status == "" {
		status = model.ReviewPending
	}
	switch status {
	case model.ReviewPending, model.ReviewApproved, model.ReviewRejected:
	default:
		return nil, ErrBadReviewStatus
	}

	return s.review.QueryByStatus(ctx, string(status))
}

// Decide records a moderator's decision on a pending review. Approving
// publishes the chapter (or schedules it if it has a publish date);
// rejecting sends it back to draft.
func (s *ChapterReviewService) Decide(ctx context.Context, reviewerID string, reviewID int64, status model.ReviewStatus, comment string) error {
	err := s.review.Edit(ctx, reviewID, status, reviewerID, comment)
	switch {
	case errors.Is(err, repository.ErrBadReviewStatus):
		return ErrBadReviewDecision
	case errors.Is(err, sql.ErrNoRows):
		return ErrReviewNotPending
	}
	return err
}

// EditComment changes the comment on a decided review, and makes the
// moderator with ID userID who edits it the review's reviewer. A pending
// review gets its comment when it is decided, through Decide.
func (s *ChapterReviewService) EditComment(ctx context.Context, reviewID int64, userID string, comment string) error {
	err := s.review.EditComment(ctx, reviewID, userID, comment)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrReviewNotDecided
	}
	return err
}

// Delete deletes a review. If its chapter is still waiting on review
// (submitted), the chapter goes back to draft so the author can edit it.
// A chapter that was already decided keeps its state.
func (s *ChapterReviewService) Delete(ctx context.Context, reviewID int64) error {
	chapter, err := s.review.QueryById(ctx, reviewID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrReviewNotExist
	case err != nil:
		return err
	}

	err = s.review.Delete(ctx, reviewID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrReviewNotExist // deleted in the meantime
	case err != nil:
		return err
	}

	if chapter.State != model.ChapterSubmitted {
		return nil
	}
	err = s.chapter.Edit(ctx, chapter.NovelID, chapter.Episode,
		map[string]any{"State": string(model.ChapterDraft)})
	if errors.Is(err, sql.ErrNoRows) {
		return nil // chapter deleted in the meantime; nothing to reset
	}
	return err
}
