package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"neetneko/backend/internal/model"
	"sort"
	"strings"
	"time"
)

// CreateTableChapter creates the chapter table if it does not exist yet, with a
// unique index so a novel cannot have two chapters with the same episode.
// Deleting a novel also deletes its chapters. It is safe to call on every startup.
func CreateTableChapter(ctx context.Context) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS chapter (
			id text PRIMARY KEY,
			novel text NOT NULL REFERENCES novel(id) ON DELETE CASCADE,
			episode integer NOT NULL,
			title text NOT NULL,
			contents text,
			state text NOT NULL CHECK(state IN ('draft', 'submitted', 'scheduled', 'published')) DEFAULT 'draft',
			publish_at datetime,
			created_at datetime NOT NULL,
			updated_at datetime NOT NULL
		);
		CREATE UNIQUE INDEX IF NOT EXISTS chapter_novel_episode
		ON chapter (novel, episode);
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// InsertChapter creates a new draft chapter in the novel with ID novelID and
// returns the new chapter's ID.
// episode is set by the caller rather than counted up automatically, so an
// author can create e.g. episode 999 even if the novel has fewer chapters.
// It fails if the novel does not exist or already has a chapter with that episode.
func InsertChapter(ctx context.Context, novelID string, episode int, title string, contents string) (*string, error) {
	db := GetDbInstance()
	c := model.NewChapter(novelID, episode, title, contents)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO chapter (id, novel, episode, title, contents, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?);`,
		c.ID,
		c.NovelID,
		c.Episode,
		c.Title,
		c.Contents,
		c.CreatedAt,
		c.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &c.ID, err
}

// QueryChapter looks up the chapter with the given episode in the novel with ID
// novelId and returns it, contents included.
// It returns sql.ErrNoRows if there is no such chapter.
func QueryChapter(ctx context.Context, novelId string, episode int) (*model.Chapter, error) {
	db := GetDbInstance()

	// List the columns instead of SELECT *, so the order always matches Scan.
	row := db.QueryRowContext(ctx, `
		SELECT id, novel, episode, title, contents, state, publish_at, created_at, updated_at
		FROM chapter
		WHERE novel = ? and episode = ?
		`, novelId, episode)

	var c model.Chapter
	err := row.Scan(
		&c.ID,
		&c.NovelID,
		&c.Episode,
		&c.Title,
		&c.Contents,
		&c.State,
		&c.PublishAt,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// QueryChapters lists the chapters of the novel with ID novelId, sorted by
// episode, without their contents. It returns an empty slice if the novel has
// no chapters.
func QueryChapters(ctx context.Context, novelId string) ([]model.ChapterSimplify, error) {
	db := GetDbInstance()

	// List the columns instead of SELECT *, so the order always matches Scan.
	rows, err := db.QueryContext(ctx, `
		SELECT novel, episode, title, state, publish_at
		FROM chapter
		WHERE novel = ?
		ORDER BY episode;
		`, novelId)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	c := make([]model.ChapterSimplify, 0)

	for rows.Next() {
		var tmp model.ChapterSimplify
		err := rows.Scan(
			&tmp.NovelID,
			&tmp.Episode,
			&tmp.Title,
			&tmp.State,
			&tmp.PublishAt,
		)

		if err != nil {
			return nil, err
		}

		c = append(c, tmp)
	}

	if err = rows.Err(); err != nil {
		return make([]model.ChapterSimplify, 0), err
	}

	return c, nil
}

// chapterColumns maps the Chapter fields that UpdateChapter may change to their
// column names in the chapter table. ID, NovelID and CreatedAt are left out on
// purpose, and updated_at is set automatically.
var chapterColumns = map[string]string{
	"Episode":   "episode",
	"Title":     "title",
	"Contents":  "contents",
	"State":     "state",
	"PublishAt": "publish_at",
}

// UpdateChapter changes the given fields of the chapter with the given episode
// in the novel with ID novelID. changes maps a Chapter field name to its new
// value, e.g.
//
//	UpdateChapter(ctx, novelID, 3, map[string]any{"Title": "New title", "Episode": 4})
//
// updated_at is set to now. It returns sql.ErrNoRows if there is no such
// chapter. Changing Episode fails if the novel already has that episode.
func UpdateChapter(ctx context.Context, novelID string, episode int, changes map[string]any) error {
	if len(changes) == 0 {
		return errors.New("no fields to update")
	}

	fields := make([]string, 0, len(changes))
	for field := range changes {
		if _, ok := chapterColumns[field]; !ok {
			return fmt.Errorf("field %q cannot be changed", field)
		}
		fields = append(fields, field)
	}
	sort.Strings(fields)

	sets := make([]string, 0, len(fields)+1)
	args := make([]any, 0, len(fields)+2)
	for _, field := range fields {
		value := changes[field]
		sets = append(sets, chapterColumns[field]+" = ?")
		args = append(args, value)
	}

	sets = append(sets, "updated_at = ?")
	args = append(args, time.Now().UTC())
	args = append(args, novelID)
	args = append(args, episode)

	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE chapter SET "+strings.Join(sets, ", ")+" WHERE novel = ? AND episode = ?;",
		args...,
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

// DeleteChapter deletes the chapter with the given episode in the novel with
// ID novelID. Its chapter_review rows and any reading_progress rows pointing
// to it are deleted with it by ON DELETE CASCADE.
// It returns sql.ErrNoRows if there is no such chapter.
func DeleteChapter(ctx context.Context, novelID string, episode int) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		DELETE FROM chapter
		WHERE novel = ? AND episode = ?;`,
		novelID,
		episode,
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
