package model

import "time"

// Chapter is a row in the chapter table.
// (NovelID, Episode) is unique: a novel cannot have two chapters with the same episode.
type Chapter struct {
	ID        string // UUID
	NovelID   string // column "novel", references novel.id
	Episode   int
	Title     string
	Contents  string
	State     ChapterState // default ChapterDraft
	PublishAt *time.Time   // nil = not scheduled
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ChapterSimplify struct {
	NovelID   string
	Episode   int
	Title     string
	State     ChapterState
	PublishAt *time.Time
}

// NewChapter builds a new Chapter for the novel with ID novelID.
// ID is a random UUID v4, State is ChapterDraft, PublishAt is nil,
// and CreatedAt and UpdatedAt are set to now (UTC).
func NewChapter(novelID string, episode int, title, contents string) Chapter {
	now := time.Now().UTC()
	return Chapter{
		ID:        newID(),
		NovelID:   novelID,
		Episode:   episode,
		Title:     title,
		Contents:  contents,
		State:     ChapterDraft,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
