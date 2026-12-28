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

// NovelRepository reads and writes the novel table.
type NovelRepository struct {
	db *sql.DB
}

// NewNovelRepository returns a NovelRepository that uses db.
func NewNovelRepository(db *sql.DB) *NovelRepository {
	return &NovelRepository{db: db}
}

// CreateTable creates the novel table if it does not exist yet.
// Deleting a user also deletes the novels they wrote. It is safe to call on
// every startup.
func (r *NovelRepository) CreateTable(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS novel (
			id text PRIMARY KEY,
			author text NOT NULL REFERENCES user(id) ON DELETE CASCADE,
			title text UNIQUE,
			description text,
			cover_url text,
			review_status text NOT NULL CHECK(review_status IN ('pending', 'approved', 'rejected')) DEFAULT 'pending',
			hidden integer NOT NULL DEFAULT 0,
			publish_at datetime,
			created_at datetime NOT NULL,
			updated_at datetime NOT NULL,
			deleted_at datetime
			);
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Insert creates a new novel by the user with ID authorID and returns the
// new novel's ID. description and coverURL may be empty strings.
// It assumes the caller has checked that authorID and title are not empty.
// It fails if the title is already taken or the author does not exist.
func (r *NovelRepository) Insert(ctx context.Context, authorID string, title string, description string, coverURL string) (string, error) {
	m := model.NewNovel(authorID, title, description, coverURL)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO novel (id, author, title, description, cover_url, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?);`,
		m.ID,
		m.AuthorID,
		m.Title,
		m.Description,
		m.CoverURL,
		m.CreatedAt,
		m.UpdatedAt,
	)
	if err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}
	return m.ID, nil
}

// Query looks up the novel with the given ID and returns it.
// A novel waiting to be deleted is still returned, with DeletedAt set; hiding
// it is up to the caller.
// It returns sql.ErrNoRows if there is no novel with that ID.
func (r *NovelRepository) GetById(ctx context.Context, novelID string) (*model.Novel, error) {
	// List the columns instead of SELECT *, so the order always matches Scan.
	row := r.db.QueryRowContext(ctx, `
		SELECT id, author, title, description, cover_url, review_status,
		       hidden, publish_at, created_at, updated_at, deleted_at
		FROM novel
		WHERE id = ?;
	`, novelID)

	var n model.Novel
	err := row.Scan(
		&n.ID,
		&n.AuthorID,
		&n.Title,
		&n.Description,
		&n.CoverURL,
		&n.ReviewStatus,
		&n.Hidden,
		&n.PublishAt,
		&n.CreatedAt,
		&n.UpdatedAt,
		&n.DeletedAt, // *time.Time, so NULL scans as nil
	)
	if err != nil {
		return nil, err // sql.ErrNoRows when the novel does not exist
	}

	return &n, nil
}

// novelColumns maps the Novel fields that Edit may change to their
// column names in the novel table. ID, AuthorID and CreatedAt are left out on
// purpose, and updated_at is set automatically.
var novelColumns = map[string]string{
	"Title":        "title",
	"Description":  "description",
	"CoverURL":     "cover_url",
	"ReviewStatus": "review_status",
	"Hidden":       "hidden",
	"PublishAt":    "publish_at",
	"DeletedAt":    "deleted_at",
}

// Edit changes the given fields of the novel with ID novelID.
// changes maps a Novel field name to its new value, e.g.
//
//	r.Edit(ctx, id, map[string]any{"Title": "New title", "Hidden": true})
//
// updated_at is set to now. It returns sql.ErrNoRows if there is no novel
// with that ID.
func (r *NovelRepository) Edit(ctx context.Context, novelID string, changes map[string]any) (*string, error) {
	if len(changes) == 0 {
		return nil, errors.New("no fields to update")
	}

	fields := make([]string, 0, len(changes))
	for field := range changes {
		if _, ok := novelColumns[field]; !ok {
			return nil, fmt.Errorf("field %q cannot be changed", field)
		}
		fields = append(fields, field)
	}
	sort.Strings(fields)

	sets := make([]string, 0, len(fields)+1)
	args := make([]any, 0, len(fields)+2)
	for _, field := range fields {
		value := changes[field]
		sets = append(sets, novelColumns[field]+" = ?")
		args = append(args, value)
	}

	sets = append(sets, "updated_at = ?")
	args = append(args, time.Now().UTC())
	args = append(args, novelID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE novel SET "+strings.Join(sets, ", ")+" WHERE id = ?;",
		args...,
	)
	if err != nil {
		return nil, err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, sql.ErrNoRows
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &novelID, nil
}

// DeleteExpired permanently deletes every novel whose deletion deadline
// (deleted_at, set by ScheduleDeletion) is before today, comparing dates
// only (UTC). Their chapters, chapter reviews, tags and reading progress are
// deleted with them by ON DELETE CASCADE. Meant to run as a periodic cleanup
// job; finding nothing to delete is not an error.
func (r *NovelRepository) DeleteExpired(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Only delete based on date not time.
	_, err = tx.ExecContext(ctx,
		"DELETE FROM novel WHERE deleted_at < date('now');",
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// ScheduleDeletion marks the novel with ID novelID for deletion by
// setting deleted_at to 90 days from now (UTC). DeleteExpired deletes it once
// that date has passed. To cancel, set DeletedAt to nil with Edit.
// It returns sql.ErrNoRows if there is no novel with that ID.
func (r *NovelRepository) ScheduleDeletion(ctx context.Context, novelID string) (*string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE novel SET deleted_at = ? WHERE id = ?;",
		time.Now().UTC().AddDate(0, 0, 90), novelID,
	)

	if err != nil {
		return nil, err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if n <= 0 {
		return nil, sql.ErrNoRows
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &novelID, nil
}

// likeEscaper escapes the LIKE wildcards % and _ (and the escape character
// itself) so they match literally.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// GetByTitle returns up to limit novels whose title contains query,
// ignoring case for ASCII letters, newest first. Novels marked for deletion
// and hidden novels are left out. It returns an empty slice, not an error,
// if nothing matches.
func (r *NovelRepository) GetByTitle(ctx context.Context, query string, limit int) ([]model.Novel, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, author, title, description, cover_url, review_status,
		       hidden, publish_at, created_at, updated_at, deleted_at
		FROM novel
		WHERE title LIKE ? ESCAPE '\'
		  AND deleted_at IS NULL
		  AND hidden = 0
		ORDER BY created_at DESC
		LIMIT ?;
	`, "%"+likeEscaper.Replace(query)+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanNovels(rows)
}

// GetByAuthor returns every novel by the user with ID authorID, most recently
// updated first. Hidden novels are included, so only show the result to the
// author. Novels marked for deletion are left out. It returns an empty slice,
// not an error, if there are none.
func (r *NovelRepository) GetByAuthor(ctx context.Context, authorID string) ([]model.Novel, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, author, title, description, cover_url, review_status,
		       hidden, publish_at, created_at, updated_at, deleted_at
		FROM novel
		WHERE author = ?
		  AND deleted_at IS NULL
		ORDER BY updated_at DESC;
	`, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanNovels(rows)
}

// GetByTag returns up to limit novels that have every tag in tagIDs, newest
// first. Duplicate IDs in tagIDs are ignored. Novels marked for deletion and
// hidden novels are left out. It returns an empty slice, not an error, if
// nothing matches.
func (r *NovelRepository) GetByTag(ctx context.Context, tagIDs []int64, limit int) ([]model.Novel, error) {
	if len(tagIDs) == 0 {
		return nil, errors.New("no tags to filter by")
	}

	// Drop duplicates, or the HAVING count below could never match.
	seen := make(map[int64]bool, len(tagIDs))
	args := make([]any, 0, len(tagIDs)+2)
	for _, id := range tagIDs {
		if !seen[id] {
			seen[id] = true
			args = append(args, id)
		}
	}
	placeholders := strings.Repeat("?, ", len(args)-1) + "?"
	args = append(args, len(args), limit)

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, author, title, description, cover_url, review_status,
		       hidden, publish_at, created_at, updated_at, deleted_at
		FROM novel
		WHERE deleted_at IS NULL
		  AND hidden = 0
		  AND id IN (
			SELECT novel
			FROM novel_tag
			WHERE tag IN (`+placeholders+`)
			GROUP BY novel
			HAVING COUNT(*) = ?
		  )
		ORDER BY created_at DESC
		LIMIT ?;
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanNovels(rows)
}

// scanNovels reads every row of a query that selects the novel columns in
// the order GetById uses. It returns an empty slice if there are no rows.
func scanNovels(rows *sql.Rows) ([]model.Novel, error) {
	novels := []model.Novel{}
	for rows.Next() {
		var n model.Novel
		if err := rows.Scan(
			&n.ID,
			&n.AuthorID,
			&n.Title,
			&n.Description,
			&n.CoverURL,
			&n.ReviewStatus,
			&n.Hidden,
			&n.PublishAt,
			&n.CreatedAt,
			&n.UpdatedAt,
			&n.DeletedAt,
		); err != nil {
			return nil, err
		}
		novels = append(novels, n)
	}

	return novels, rows.Err()
}
