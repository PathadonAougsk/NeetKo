package repository

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"strings"
)

// NovelTagRepository reads and writes the novel_tag table.
type NovelTagRepository struct {
	db *sql.DB
}

// NewNovelTagRepository returns a NovelTagRepository that uses db.
func NewNovelTagRepository(db *sql.DB) *NovelTagRepository {
	return &NovelTagRepository{db: db}
}

// CreateTable creates the novel_tag table if it does not exist yet.
// Each row puts one tag on one novel. Deleting a novel or a tag also deletes
// its rows here. It is safe to call on every startup.
func (r *NovelTagRepository) CreateTable(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS novel_tag (
			novel text NOT NULL REFERENCES novel(id) ON DELETE CASCADE,
			tag integer NOT NULL REFERENCES tag(id) ON DELETE CASCADE,
			PRIMARY KEY (novel, tag)
		);
		CREATE INDEX IF NOT EXISTS novel_tag_tag ON novel_tag (tag);
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Insert puts the tag with ID tagID on the novel with ID novelID.
// Adding a tag the novel already has does nothing and is not an error.
// It fails if the novel or the tag does not exist.
func (r *NovelTagRepository) Insert(ctx context.Context, novelID string, tagID int64) error {
	nt := model.NewNovelTag(novelID, tagID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO novel_tag (novel, tag)
		VALUES (?, ?);`,
		nt.NovelID,
		nt.TagID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Delete takes the tag with ID tagID off the novel with ID novelID.
// It returns sql.ErrNoRows if the novel did not have that tag.
func (r *NovelTagRepository) Delete(ctx context.Context, novelID string, tagID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		DELETE FROM novel_tag
		WHERE novel = ? AND tag = ?;`,
		novelID,
		tagID,
	)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}

	return tx.Commit()
}

// QueryTagsOfNovel returns the tags on the novel with ID novelID, sorted by
// title. It returns an empty slice if the novel has no tags.
func (r *NovelTagRepository) QueryTagsOfNovel(ctx context.Context, novelID string) ([]model.Tag, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT tag.id, tag.title, tag.nsfw
		FROM novel_tag
		JOIN tag ON tag.id = novel_tag.tag
		WHERE novel_tag.novel = ?
		ORDER BY tag.title;
	`, novelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	t := make([]model.Tag, 0)

	for rows.Next() {
		var tmp model.Tag
		err := rows.Scan(
			&tmp.ID,
			&tmp.Title,
			&tmp.NSFW,
		)
		if err != nil {
			return nil, err
		}

		t = append(t, tmp)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return t, nil
}

// QueryNovelIDsWithTags returns the IDs of the novels that have every tag in
// tagIDs (for filtering novels by tags, DS-SEARCH-02). Duplicate IDs in tagIDs
// are ignored. It returns an empty slice if no novel matches.
func (r *NovelTagRepository) QueryNovelIDsWithTags(ctx context.Context, tagIDs []int64) ([]string, error) {
	if len(tagIDs) == 0 {
		return nil, errors.New("no tags to filter by")
	}

	// Drop duplicates, or the HAVING count below could never match.
	seen := make(map[int64]bool, len(tagIDs))
	args := make([]any, 0, len(tagIDs)+1)
	for _, id := range tagIDs {
		if !seen[id] {
			seen[id] = true
			args = append(args, id)
		}
	}
	placeholders := strings.Repeat("?, ", len(args)-1) + "?"
	args = append(args, len(args))
	rows, err := r.db.QueryContext(ctx, `
		SELECT novel
		FROM novel_tag
		WHERE tag IN (`+placeholders+`)
		GROUP BY novel
		HAVING COUNT(*) = ?
		ORDER BY novel;
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]string, 0)

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}
