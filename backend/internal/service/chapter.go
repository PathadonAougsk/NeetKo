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

// ChapterService handles the chapters of a novel. A chapter is found by its
// novel and its episode number, which is unique within the novel.
type ChapterService struct {
	chapter *repository.ChapterRepository
	novel   *repository.NovelRepository
}

var (
	ErrChapterNotExist   = errors.New("This chapter doesn't exist!")
	ErrDuplicateEpisode  = errors.New("This novel already has a chapter with this episode!")
	ErrInvalidEpisode    = errors.New("Episode must be 1 or more!")
	ErrEmptyChapterTitle = errors.New("Please enter a chapter title!")
)

func NewChapterService(chapter *repository.ChapterRepository, novel *repository.NovelRepository) *ChapterService {
	return &ChapterService{chapter: chapter, novel: novel}
}

// checkAuthor returns ErrNovelNotExist if there is no novel with ID novelID,
// and ErrDontHavePermission if userID is not its author.
func checkAuthor(ctx context.Context, novels *repository.NovelRepository, userID, novelID string) error {
	novel, err := novels.GetById(ctx, novelID)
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

// Insert creates a draft chapter in the novel with ID novelID and returns
// its ID. Only the novel's author may add chapters.
func (s *ChapterService) Insert(ctx context.Context, userID, novelID string, episode int, title, contents string) (*string, error) {
	if episode < 1 {
		return nil, ErrInvalidEpisode
	}
	if strings.TrimSpace(title) == "" {
		return nil, ErrEmptyChapterTitle
	}
	if err := checkAuthor(ctx, s.novel, userID, novelID); err != nil {
		return nil, err
	}

	id, err := s.chapter.Insert(ctx, novelID, episode, title, contents)
	switch {
	case errors.Is(err, sqlite3.ErrConstraintUnique):
		return nil, ErrDuplicateEpisode
	case err != nil:
		return nil, err
	}
	return id, nil
}

// Edit changes the given fields of a chapter. changes maps a Chapter field
// name ("Episode", "Title", "Contents", "PublishAt") to its new value. Only
// the novel's author may edit its chapters.
func (s *ChapterService) Edit(ctx context.Context, userID, novelID string, episode int, changes map[string]any) error {
	if e, ok := changes["Episode"].(int); ok && e < 1 {
		return ErrInvalidEpisode
	}
	if t, ok := changes["Title"].(string); ok && strings.TrimSpace(t) == "" {
		return ErrEmptyChapterTitle
	}
	if err := checkAuthor(ctx, s.novel, userID, novelID); err != nil {
		return err
	}

	err := s.chapter.Edit(ctx, novelID, episode, changes)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrChapterNotExist
	case errors.Is(err, sqlite3.ErrConstraintUnique):
		return ErrDuplicateEpisode
	}
	return err
}

// Delete deletes a chapter, with its reviews and the reading progress that
// points to it. Only the novel's author may delete its chapters.
func (s *ChapterService) Delete(ctx context.Context, userID, novelID string, episode int) error {
	if err := checkAuthor(ctx, s.novel, userID, novelID); err != nil {
		return err
	}

	err := s.chapter.Delete(ctx, novelID, episode)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrChapterNotExist
	}
	return err
}

// GetAll lists the chapters of the novel with ID novelID, sorted by episode,
// without their contents. It returns ErrNovelNotExist if there is no such
// novel, so an unknown novel is not mistaken for one with no chapters.
func (s *ChapterService) GetAll(ctx context.Context, novelID string) ([]model.ChapterSimplify, error) {
	_, err := s.novel.GetById(ctx, novelID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNovelNotExist
	case err != nil:
		return nil, err
	}

	return s.chapter.QueryByNovel(ctx, novelID)
}

// Get returns one chapter of the novel with ID novelID, contents included.
func (s *ChapterService) Get(ctx context.Context, novelID string, episode int) (*model.Chapter, error) {
	chapter, err := s.chapter.Query(ctx, novelID, episode)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrChapterNotExist
	}
	return chapter, err
}
