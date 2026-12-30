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
	ErrEmptySearch        = errors.New("Please enter a title to search for!")
)

func NewNovelService(novel *repository.NovelRepository) *NovelService {
	return &NovelService{novel: novel}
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

	id, err := s.novel.Edit(ctx, novelID, changes)
	switch {
	case errors.Is(err, sqlite3.ErrConstraintUnique):
		return nil, ErrDuplicateTitle
	case err != nil:
		return nil, err
	}

	return id, nil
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

func (s *NovelService) Insert(ctx context.Context, authorID string, title string, description string, coverURL *string) (*string, error) {
	cover := ""
	if coverURL != nil {
		cover = *coverURL
	}

	id, err := s.novel.Insert(ctx, authorID, title, description, cover)
	switch {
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

// GetByUUID returns every novel written by the user with ID authorID.
func (s *NovelService) GetByUUID(ctx context.Context, authorID string) ([]model.Novel, error) {
	return s.novel.GetByAuthor(ctx, authorID)
}

var ErrNoTags = errors.New("Please choose at least one tag!")

// GetByTag returns the novels that have every tag in tagIDs.
func (s *NovelService) GetByTag(ctx context.Context, tagIDs []int64) ([]model.Novel, error) {
	if len(tagIDs) == 0 {
		return nil, ErrNoTags
	}

	return s.novel.GetByTag(ctx, tagIDs, searchLimit)
}
