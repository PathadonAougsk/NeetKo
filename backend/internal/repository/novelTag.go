package repository

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"strings"
)

// CreateTableNovelTag creates the novel_tag table if it does not exist yet.
// Each row puts one tag on one novel. Deleting a novel or a tag also deletes
// its rows here. It is safe to call on every startup.
func CreateTableNovelTag(ctx context.Context) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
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

// InsertNovelTag puts the tag with ID tagID on the novel with ID novelID.
// Adding a tag the novel already has does nothing and is not an error.
// It fails if the novel or the tag does not exist.
func InsertNovelTag(ctx context.Context, novelID string, tagID int64) error {
	db := GetDbInstance()
	nt := model.NewNovelTag(novelID, tagID)

	tx, err := db.BeginTx(ctx, nil)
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

// DeleteNovelTag takes the tag with ID tagID off the novel with ID novelID.
// It returns sql.ErrNoRows if the novel did not have that tag.
func DeleteNovelTag(ctx context.Context, novelID string, tagID int64) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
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
func QueryTagsOfNovel(ctx context.Context, novelID string) ([]model.Tag, error) {
	db := GetDbInstance()

	rows, err := db.QueryContext(ctx, `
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
func QueryNovelIDsWithTags(ctx context.Context, tagIDs []int64) ([]string, error) {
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

	db := GetDbInstance()
	rows, err := db.QueryContext(ctx, `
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
