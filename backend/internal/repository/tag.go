package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"neetneko/backend/internal/model"
	"sort"
	"strings"
)

// CreateTagTable creates the tag table if it does not exist yet.
// It is safe to call on every startup.
func CreateTagTable(ctx context.Context) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS tag(
			id integer PRIMARY KEY AUTOINCREMENT,
			title text NOT NULL UNIQUE,
			nsfw int NOT NULL CHECK(nsfw IN (0,1)) DEFAULT 0
		);
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// InsertTag creates a new tag and returns the ID the database gave it.
// nsfw marks the tag as not safe for work. It fails if the title is already taken.
func InsertTag(ctx context.Context, title string, nsfw bool) (*int64, error) {
	db := GetDbInstance()
	t := model.NewTag(title, nsfw)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row, err := tx.ExecContext(ctx, `
		INSERT INTO tag (title, nsfw)
		VALUES (?,?);`, t.Title, t.ConvertNSFWToInt(),
	)

	if err != nil {
		return nil, err
	}

	id, err := row.LastInsertId()
	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}
	return &id, err
}

// QueryTags lists every tag, sorted by ID. It returns an empty slice if there
// are no tags.
func QueryTags(ctx context.Context) ([]model.Tag, error) {
	db := GetDbInstance()

	// List the columns instead of SELECT *, so the order always matches Scan.
	rows, err := db.QueryContext(ctx, `
		SELECT id, title, nsfw
		FROM tag
		ORDER BY id;
		`)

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

// tagColumns maps the Tag fields that UpdateTag may change to their column
// names in the tag table. ID is left out on purpose.
var tagColumns = map[string]string{
	"Title": "title",
	"NSFW":  "nsfw",
}

// UpdateTag changes the given fields of the tag with ID id. changes maps a Tag
// field name to its new value, e.g.
//
//	UpdateTag(ctx, id, map[string]any{"Title": "Fantasy", "NSFW": false})
//
// It returns sql.ErrNoRows if there is no tag with that ID, and fails if the
// new title is already taken.
func UpdateTag(ctx context.Context, id int64, changes map[string]any) error {
	if len(changes) == 0 {
		return errors.New("no fields to update")
	}

	fields := make([]string, 0, len(changes))
	for field := range changes {
		if _, ok := tagColumns[field]; !ok {
			return fmt.Errorf("field %q cannot be changed", field)
		}
		fields = append(fields, field)
	}
	sort.Strings(fields) // same SQL text for the same set of fields

	sets := make([]string, 0, len(fields)+1)
	args := make([]any, 0, len(fields)+2)
	for _, field := range fields {
		value := changes[field]
		sets = append(sets, tagColumns[field]+" = ?")
		args = append(args, value)
	}

	args = append(args, id)

	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE tag SET "+strings.Join(sets, ", ")+" WHERE id = ?;",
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

// DeleteTag deletes the tag with ID id. Novels that had the tag lose it too,
// because novel_tag rows are deleted with it.
// It returns sql.ErrNoRows if there is no tag with that ID.
func DeleteTag(ctx context.Context, id int64) error {
	db := GetDbInstance()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		DELETE FROM tag
		WHERE id = ?;`,
		id,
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
