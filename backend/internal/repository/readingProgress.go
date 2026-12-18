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

// ReadingProgressRepository reads and writes the reading_progress table.
type ReadingProgressRepository struct {
	db *sql.DB
}

// NewReadingProgressRepository returns a ReadingProgressRepository that uses db.
func NewReadingProgressRepository(db *sql.DB) *ReadingProgressRepository {
	return &ReadingProgressRepository{db: db}
}

// CreateTable creates the reading_progress table if it does not
// exist yet. It holds one row per user per novel: the last chapter the user
// read in that novel. Deleting the user, the novel or the chapter also deletes
// the rows that point to it. It is safe to call on every startup.
func (r *ReadingProgressRepository) CreateTable(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS reading_progress(
			user text NOT NULL REFERENCES user(id) ON DELETE CASCADE,
			novel text NOT NULL REFERENCES novel(id) ON DELETE CASCADE,
			chapter text NOT NULL REFERENCES chapter(id) ON DELETE CASCADE,
			updated_at datetime,
		 	PRIMARY KEY (user, novel)
		);
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Insert records that the user with ID userID has read up to
// the chapter with ID chapterID in the novel with ID novelID.
// It fails if the user already has progress in that novel (use
// Update instead), or if the user, novel or chapter does not
// exist.
func (r *ReadingProgressRepository) Insert(ctx context.Context, userID string, novelID string, chapterID string) error {
	rp := model.NewReadingProgress(userID, novelID, chapterID)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO reading_progress (user, novel, chapter, updated_at)
		VALUES (?, ?, ?, ?);`,
		rp.UserID,
		rp.NovelID,
		rp.ChapterID,
		rp.UpdatedAt,
	)

	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return err
}

// QueryByUser lists the reading progress of the user with ID
// userID in every novel they have started, least recently updated first.
// It returns an empty slice if the user has no progress.
func (r *ReadingProgressRepository) QueryByUser(ctx context.Context, userID string) ([]model.ReadingProgress, error) {
	// List the columns instead of SELECT *, so the order always matches Scan.
	rows, err := r.db.QueryContext(ctx, `
		SELECT user, novel, chapter, updated_at
		FROM reading_progress
		WHERE user = ?
		ORDER BY updated_at;
		`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rp := make([]model.ReadingProgress, 0)

	for rows.Next() {
		var tmp model.ReadingProgress
		err := rows.Scan(
			&tmp.UserID,
			&tmp.NovelID,
			&tmp.ChapterID,
			&tmp.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		rp = append(rp, tmp)
	}

	if err = rows.Err(); err != nil {
		return make([]model.ReadingProgress, 0), err
	}

	return rp, nil
}

// readingProgressColumns maps the ReadingProgress field names that
// Update accepts to their column names in the reading_progress
// table.
var readingProgressColumns = map[string]string{
	"ChapterID": "chapter",
}

// Update changes the reading progress of the user with ID
// userID in the novel with ID novelID. changes maps ReadingProgress field
// names to new values; only ChapterID can be changed. updated_at is set to now.
// It returns an error if changes is empty or names a field that cannot be
// changed, and sql.ErrNoRows if the user has no progress in that novel.
func (r *ReadingProgressRepository) Update(ctx context.Context, userID string, novelID string, changes map[string]any) error {
	if len(changes) == 0 {
		return errors.New("no fields to update")
	}

	fields := make([]string, 0, len(changes))
	for field := range changes {
		if _, ok := readingProgressColumns[field]; !ok {
			return fmt.Errorf("field %q cannot be changed", field)
		}
		fields = append(fields, field)
	}
	sort.Strings(fields) // same SQL text for the same set of fields

	sets := make([]string, 0, len(fields)+1)
	args := make([]any, 0, len(fields)+3)
	for _, field := range fields {
		value := changes[field]
		sets = append(sets, readingProgressColumns[field]+" = ?")
		args = append(args, value)
	}

	sets = append(sets, "updated_at = ?")
	args = append(args, time.Now().UTC())

	args = append(args, userID)
	args = append(args, novelID)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE reading_progress SET "+strings.Join(sets, ", ")+" WHERE user = ? and novel = ?;",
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

// Delete removes the reading progress of the user with ID
// userID in the novel with ID novelID.
// It returns sql.ErrNoRows if the user had no progress in that novel.
func (r *ReadingProgressRepository) Delete(ctx context.Context, userID string, novelID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		DELETE FROM reading_progress
		WHERE user = ? AND novel = ?;`,
		userID,
		novelID,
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
