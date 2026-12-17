package model

import "time"

// ChapterReview is a row in the chapter_review table. One is added each time
// an author who is not trusted submits a chapter.
type ChapterReview struct {
	ID         int64  // auto-increment
	ChapterID  string // column "chapter", references chapter.id
	Status     ReviewStatus
	Contents   string  // copy of the chapter text that was reviewed
	Comment    string  // reviewer's comment, empty while pending
	ReviewerID *string // column "reviewer", references user.id; nil while pending
	CreatedAt  time.Time
}

// NewChapterReview builds a pending review for the chapter with ID chapterID.
// contents is a copy of the chapter text being reviewed. ID is left at 0 (the
// database assigns it), Status is ReviewPending, Comment is empty,
// ReviewerID is nil, and CreatedAt is set to now (UTC).
func NewChapterReview(chapterID, contents string) ChapterReview {
	return ChapterReview{
		ChapterID: chapterID,
		Status:    ReviewPending,
		Contents:  contents,
		CreatedAt: time.Now().UTC(),
	}
}
