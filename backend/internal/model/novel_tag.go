package model

// NovelTag is a row in the novel_tag table: it links one novel to one tag.
// The primary key is (NovelID, TagID).
type NovelTag struct {
	NovelID string // column "novel", references novel.id
	TagID   int64  // column "tag", references tag.id
}

// NewNovelTag builds a NovelTag that puts the tag with ID tagID on the novel
// with ID novelID.
func NewNovelTag(novelID string, tagID int64) NovelTag {
	return NovelTag{
		NovelID: novelID,
		TagID:   tagID,
	}
}
