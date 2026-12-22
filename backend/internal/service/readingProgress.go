package service

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"neetneko/backend/internal/repository"
)

// ReadingProgressService keeps track of the last chapter each user read in
// each novel.
type ReadingProgressService struct {
	progress *repository.ReadingProgressRepository
	chapter  *repository.ChapterRepository
}

var ErrProgressNotExist = errors.New("You have no reading progress in this novel!")

func NewReadingProgressService(progress *repository.ReadingProgressRepository, chapter *repository.ChapterRepository) *ReadingProgressService {
	return &ReadingProgressService{progress: progress, chapter: chapter}
}

// Save records that the user has read up to the given episode of the novel,
// replacing their earlier progress in it if there is any.
func (s *ReadingProgressService) Save(ctx context.Context, userID, novelID string, episode int) error {
	chapter, err := s.chapter.Query(ctx, novelID, episode)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrChapterNotExist
	case err != nil:
		return err
	}

	// Most saves move existing progress forward, so try that first and only
	// insert when the user has none in this novel yet.
	err = s.progress.Edit(ctx, userID, novelID, map[string]any{"ChapterID": chapter.ID})
	if errors.Is(err, sql.ErrNoRows) {
		return s.progress.Insert(ctx, userID, novelID, chapter.ID)
	}
	return err
}

// GetByUser lists the user's progress in every novel they have started.
func (s *ReadingProgressService) GetByUser(ctx context.Context, userID string) ([]model.ReadingProgress, error) {
	return s.progress.QueryByUser(ctx, userID)
}

// Delete forgets the user's progress in the novel.
func (s *ReadingProgressService) Delete(ctx context.Context, userID, novelID string) error {
	err := s.progress.Delete(ctx, userID, novelID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrProgressNotExist
	}
	return err
}
