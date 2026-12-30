package service

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"neetneko/backend/internal/repository"
	"strings"

	"github.com/mattn/go-sqlite3"
)

type NovelService struct {
	novel *repository.NovelRepository
}

var (
	ErrDuplicateTitle     = errors.New("This title already exist!")
	ErrNovelNotExist      = errors.New("This novel doesn't exist!")
	ErrDontHavePermission = errors.New("You dont have permission for this operation!")
	ErrBadNovelStatus     = errors.New("You can only submit a draft or rejected novel for review!")
	ErrNovelNotPending    = errors.New("This novel isn't waiting for review!")
	ErrEmptySearch        = errors.New("Please enter a title to search for!")
)

func NewNovelService(novel *repository.NovelRepository) *NovelService {
	return &NovelService{novel: novel}
}

func (s *NovelService) Restore(ctx context.Context, userID, novelID string) (*string, error) {
	novel, err := s.novel.GetById(ctx, novelID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNovelNotExist
	case err != nil:
		return nil, err
	case novel.AuthorID != userID:
		return nil, ErrDontHavePermission
	}

	id, err := s.novel.Edit(ctx, novelID, map[string]any{"DeletedAt": nil})
	if err != nil {
		return nil, err
	}

	return id, nil
}

// DeleteExpired permanently deletes the novels whose 90 days are over.
func (s *NovelService) DeleteExpired(ctx context.Context) error {
	return s.novel.DeleteExpired(ctx)
}

func (s *NovelService) Delete(ctx context.Context, userID, novelID string) (*string, error) {
	novel, err := s.novel.GetById(ctx, novelID)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNovelNotExist
	case err != nil:
		return nil, err
	case novel.AuthorID != userID:
		return nil, ErrDontHavePermission
	}

	id, err := s.novel.ScheduleDeletion(ctx, novelID)
	if err != nil {
		return nil, err
	}

	return id, nil
}

// authorCanSetStatus reports whether an author may change their novel's review
// status from current to next. Authors can only submit a draft or rejected
// novel for review. Sending the current status again is allowed.
func authorCanSetStatus(current, next model.ReviewStatus) bool {
	if next == current {
		return true
	}
	return next == model.ReviewPending &&
		(current == model.ReviewDraft || current == model.ReviewRejected)
}

// Edit changes the user's own novel. It returns ErrBadNovelStatus if changes
// has a review status the author may not set, and ErrTagNotExist if it has a tag
// that does not exist.
func (s *NovelService) Edit(ctx context.Context, userID, novelID string, changes map[string]any) (*string, error) {
	novel, err := s.novel.GetById(ctx, novelID)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNovelNotExist
	case err != nil:
		return nil, err
	case novel.AuthorID != userID:
		return nil, ErrDontHavePermission
	}

	if status, ok := changes["ReviewStatus"].(string); ok &&
		!authorCanSetStatus(novel.ReviewStatus, model.ReviewStatus(status)) {
		return nil, ErrBadNovelStatus
	}

	id, err := s.novel.Edit(ctx, novelID, changes)
	switch {
	case errors.Is(err, repository.ErrNoSuchTag):
		return nil, ErrTagNotExist
	case errors.Is(err, sqlite3.ErrConstraintUnique):
		return nil, ErrDuplicateTitle
	case err != nil:
		return nil, err
	}

	return id, nil
}

// Decide approves or rejects a pending novel. It does not check who is asking,
// so only let moderators call it. It returns ErrBadReviewDecision for any other
// status, and ErrNovelNotPending if the novel is not waiting for review or is
// marked for deletion.
func (s *NovelService) Decide(ctx context.Context, novelID string, status model.ReviewStatus) (*string, error) {
	if status != model.ReviewApproved && status != model.ReviewRejected {
		return nil, ErrBadReviewDecision
	}

	novel, err := s.novel.GetById(ctx, novelID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNovelNotExist
	case err != nil:
		return nil, err
	case novel.ReviewStatus != model.ReviewPending || novel.DeletedAt != nil:
		return nil, ErrNovelNotPending
	}

	return s.novel.Edit(ctx, novelID, map[string]any{"ReviewStatus": string(status)})
}

func (s *NovelService) CheckAuthor(ctx context.Context, userID, novelID string) error {
	novel, err := s.novel.GetById(ctx, novelID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrNovelNotExist
	case err != nil:
		return err
	case novel.AuthorID != userID:
		return ErrDontHavePermission
	}

	return nil
}

func (s *NovelService) SetCover(ctx context.Context, userID, novelID, path string) error {
	_, err := s.Edit(ctx, userID, novelID, map[string]any{"CoverURL": path})
	return err
}

func (s *NovelService) Insert(ctx context.Context, authorID string, title string, description string, coverURL *string, tagIDs []int64) (*string, error) {
	cover := ""
	if coverURL != nil {
		cover = *coverURL
	}

	id, err := s.novel.Insert(ctx, authorID, title, description, cover, tagIDs...)
	switch {
	case errors.Is(err, repository.ErrNoSuchTag):
		return nil, ErrTagNotExist
	case errors.Is(err, sqlite3.ErrConstraintUnique):
		return nil, ErrDuplicateTitle
	case err != nil:
		return nil, err
	}
	return &id, nil
}

const searchLimit = 50

// GetByTitle returns the novels whose title contains title.
func (s *NovelService) GetByTitle(ctx context.Context, title string) ([]model.Novel, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrEmptySearch
	}

	return s.novel.GetByTitle(ctx, title, searchLimit)
}

// GetByUUID returns every novel written by the user with ID authorID,
// including the ones marked for deletion.
func (s *NovelService) GetByUUID(ctx context.Context, authorID string) ([]model.Novel, error) {
	return s.novel.GetByAuthor(ctx, authorID)
}

// GetTagsByAuthor returns the tags on every novel written by the user with ID
// authorID, keyed by novel ID.
func (s *NovelService) GetTagsByAuthor(ctx context.Context, authorID string) (map[string][]model.Tag, error) {
	return s.novel.GetTagsByAuthor(ctx, authorID)
}

var ErrNoTags = errors.New("Please choose at least one tag!")

// GetByTag returns the novels that have every tag in tagIDs.
func (s *NovelService) GetByTag(ctx context.Context, tagIDs []int64) ([]model.Novel, error) {
	if len(tagIDs) == 0 {
		return nil, ErrNoTags
	}

	return s.novel.GetByTag(ctx, tagIDs, searchLimit)
}
