package service

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"neetneko/backend/internal/repository"
	"strconv"

	"github.com/mattn/go-sqlite3"
)

type TagService struct {
	tag *repository.TagRepository
}

func NewTagService(tag *repository.TagRepository) *TagService {
	return &TagService{tag: tag}
}

var (
	ErrDuplicateTag = errors.New("This tag already exist!")
	ErrTagNotExist  = errors.New("This tag doesn't exist!")
)

func (s *TagService) Insert(ctx context.Context, title string, nsfw bool) (*string, error) {
	id, err := s.tag.Insert(ctx, title, nsfw)
	switch {
	case errors.Is(err, sqlite3.ErrConstraintUnique):
		return nil, ErrDuplicateTag
	case err != nil:
		return nil, err
	}

	idText := strconv.FormatInt(*id, 10)
	return &idText, nil
}

// Edit changes the given fields of the tag with ID id. changes maps a Tag
// field name ("Title", "NSFW") to its new value.
func (s *TagService) Edit(ctx context.Context, id int64, changes map[string]any) error {
	err := s.tag.Update(ctx, id, changes)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrTagNotExist
	case errors.Is(err, sqlite3.ErrConstraintUnique):
		return ErrDuplicateTag
	}

	return err
}

// GetAll returns every tag, sorted by ID.
func (s *TagService) GetAll(ctx context.Context) ([]model.Tag, error) {
	return s.tag.QueryAll(ctx)
}

// Delete deletes the tag with ID id. Novels that had the tag lose it too.
func (s *TagService) Delete(ctx context.Context, id int64) error {
	err := s.tag.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTagNotExist
	}

	return err
}
