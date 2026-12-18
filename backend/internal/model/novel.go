package model

import "time"

// Novel is a row in the novel table.
type Novel struct {
	ID           string // UUID
	AuthorID     string // column "author", references user.id
	Title        string
	Description  string
	CoverURL     string
	ReviewStatus ReviewStatus // default ReviewPending
	Hidden       bool         // stored as 0 or 1, default false
	PublishAt    *time.Time   // nil = no scheduled publish time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time // nil = not marked for deletion
}

// NovelAcceptableEdit lists the Novel fields that NovelRepository.Update is allowed to
// change. A field that is missing here (ID, AuthorID, CreatedAt) can never be
// changed, and UpdatedAt is set automatically on every update.
var NovelAcceptableEdit = map[string]bool{
	"Title":        true,
	"Description":  true,
	"CoverURL":     true,
	"ReviewStatus": true,
	"Hidden":       true,
	"PublishAt":    true,
	"DeletedAt":    true,
}

// NewNovel builds a new Novel by the user with ID authorID.
// ID is a random UUID v4, ReviewStatus is ReviewPending, Hidden is false,
// PublishAt is nil, and CreatedAt and UpdatedAt are set to now (UTC).
func NewNovel(authorID, title, description, coverURL string) Novel {
	now := time.Now().UTC()
	return Novel{
		ID:           newID(),
		AuthorID:     authorID,
		Title:        title,
		Description:  description,
		CoverURL:     coverURL,
		ReviewStatus: ReviewPending,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}
