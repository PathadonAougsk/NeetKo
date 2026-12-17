package model

import "time"

// ReadingProgress is a row in the reading_progress table: the last chapter a
// user read in a novel. The primary key is (UserID, NovelID), so there is one
// row per user per novel.
type ReadingProgress struct {
	UserID    string // column "user", references user.id
	NovelID   string // column "novel", references novel.id
	ChapterID string // column "chapter", references chapter.id
	UpdatedAt time.Time
}

// NewReadingProgress builds a ReadingProgress saying the user with ID userID
// has read up to the chapter with ID chapterID in the novel with ID novelID.
// UpdatedAt is set to now (UTC).
func NewReadingProgress(userID, novelID, chapterID string) ReadingProgress {
	return ReadingProgress{
		UserID:    userID,
		NovelID:   novelID,
		ChapterID: chapterID,
		UpdatedAt: time.Now().UTC(),
	}
}
