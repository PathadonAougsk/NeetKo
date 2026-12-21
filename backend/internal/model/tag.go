package model

// Tag is a row in the tag table.
type Tag struct {
	ID    int64 // auto-increment
	Title string
	NSFW  bool // stored as 0 or 1, default false
}

// NewTag builds a new Tag. ID is left at 0; the database assigns it on insert.
func NewTag(title string, nsfw bool) Tag {
	return Tag{
		Title: title,
		NSFW:  nsfw,
	}
}

// ConvertNSFWToInt returns NSFW as 1 or 0, the way the tag table stores it.
func (t Tag) ConvertNSFWToInt() int {
	if t.NSFW {
		return 1
	} else {
		return 0
	}
}
