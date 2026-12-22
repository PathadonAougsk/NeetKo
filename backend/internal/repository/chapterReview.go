package repository

import (
	"context"
	"database/sql"
	"errors"
	"neetneko/backend/internal/model"
	"time"
)

// ChapterReviewRepository reads and writes the chapter_review table.
type ChapterReviewRepository struct {
	db *sql.DB
}

// NewChapterReviewRepository returns a ChapterReviewRepository that uses db.
func NewChapterReviewRepository(db *sql.DB) *ChapterReviewRepository {
	return &ChapterReviewRepository{db: db}
}

// ErrChapterNotDraft is returned by Insert when the chapter is
// not a draft, e.g. it is already submitted or published.
var ErrChapterNotDraft = errors.New("chapter is not a draft")

// ErrBadReviewStatus is returned by Edit when the new status is
// not approved or rejected.
var ErrBadReviewStatus = errors.New("review status must be approved or rejected")

// CreateTable creates the chapter_review table if it does not
// exist yet. A chapter can have many reviews (one per submission), but at most
// one pending at a time. Deleting a chapter also deletes its reviews; deleting
// the reviewer keeps the review and empties its reviewer.
// It is safe to call on every startup.
func (r *ChapterReviewRepository) CreateTable(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS chapter_review (
			id integer PRIMARY KEY AUTOINCREMENT,
			chapter text NOT NULL REFERENCES chapter(id) ON DELETE CASCADE,
			status text NOT NULL CHECK(status IN ('pending', 'approved', 'rejected')) DEFAULT 'pending',
			contents text NOT NULL,
			comment text NOT NULL DEFAULT '',
			reviewer text REFERENCES user(id) ON DELETE SET NULL,
			created_at datetime NOT NULL
		);
		CREATE UNIQUE INDEX IF NOT EXISTS chapter_review_one_pending
		ON chapter_review (chapter) WHERE status = 'pending';
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// QueryByStatus lists the chapter reviews with the given status
// ("pending", "approved" or "rejected"), oldest first. Use "pending" for the
// moderators' queue. It returns an empty slice if none match.
func (r *ChapterReviewRepository) QueryByStatus(ctx context.Context, status string) ([]model.ChapterReview, error) {
	// List the columns instead of SELECT *, so the order always matches Scan.
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, chapter, status, contents, comment, reviewer, created_at
		FROM chapter_review
		WHERE status = ?
		ORDER BY created_at, id;
	`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]model.ChapterReview, 0)

	for rows.Next() {
		var tmp model.ChapterReview
		err := rows.Scan(
			&tmp.ID,
			&tmp.ChapterID,
			&tmp.Status,
			&tmp.Contents,
			&tmp.Comment,
			&tmp.ReviewerID, // *string, so NULL scans as nil
			&tmp.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		reviews = append(reviews, tmp)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return reviews, nil
}

// QueryById returns the chapter that the review with ID reviewID is for,
// contents included. The chapter is read as it is now, so its contents may
// differ from the copy the review holds.
// It returns sql.ErrNoRows if there is no review with that ID.
func (r *ChapterReviewRepository) QueryById(ctx context.Context, reviewID int64) (*model.Chapter, error) {
	// List the columns instead of SELECT *, so the order always matches Scan.
	row := r.db.QueryRowContext(ctx, `
		SELECT c.id, c.novel, c.episode, c.title, c.contents, c.state,
		       c.publish_at, c.created_at, c.updated_at
		FROM chapter_review cr
		JOIN chapter c ON c.id = cr.chapter
		WHERE cr.id = ?;
	`, reviewID)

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
		return nil, err // sql.ErrNoRows when the review does not exist
	}

	return &c, nil
}

// Insert submits the chapter with ID chapterID for review: the
// chapter's state becomes submitted, and a pending review is added holding a
// copy of the chapter's current contents. Both happen together or not at all.
// It returns the new review's ID.
//
// It returns sql.ErrNoRows if there is no such chapter, and ErrChapterNotDraft
// if the chapter is not a draft. Deciding whether the author is trusted (and so
// skips review) is up to the caller.
func (r *ChapterReviewRepository) Insert(ctx context.Context, chapterID string) (int64, error) {
	review := model.NewChapterReview(chapterID, "") // contents are copied in SQL below
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE chapter SET state = 'submitted', updated_at = ?
		WHERE id = ? AND state = 'draft';`,
		review.CreatedAt,
		chapterID,
	)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n == 0 {
		// Tell "no such chapter" apart from "not a draft".
		var state string
		err := tx.QueryRowContext(ctx, `SELECT state FROM chapter WHERE id = ?;`, chapterID).Scan(&state)
		if err != nil {
			return 0, err // sql.ErrNoRows when the chapter does not exist
		}
		return 0, ErrChapterNotDraft
	}

	result, err = tx.ExecContext(ctx, `
		INSERT INTO chapter_review (chapter, status, contents, created_at)
		SELECT id, ?, contents, ?
		FROM chapter
		WHERE id = ?;`,
		review.Status,
		review.CreatedAt,
		chapterID,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// Edit records a moderator's decision on the pending review
// with ID reviewID. status must be model.ReviewApproved or
// model.ReviewRejected; comment may be empty. The chapter moves on with it,
// in the same transaction:
//   - rejected: the chapter goes back to draft.
//   - approved: the chapter becomes published, or scheduled if it has a
//     publish_at date.
//
// It returns ErrBadReviewStatus for any other status, and sql.ErrNoRows if
// there is no pending review with that ID (it may already be decided).
func (r *ChapterReviewRepository) Edit(ctx context.Context, reviewID int64, status model.ReviewStatus, reviewerID string, comment string) error {
	if status != model.ReviewApproved && status != model.ReviewRejected {
		return ErrBadReviewStatus
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Only a pending review can be decided, so a review is never decided twice.
	result, err := tx.ExecContext(ctx, `
		UPDATE chapter_review SET status = ?, reviewer = ?, comment = ?
		WHERE id = ? AND status = 'pending';`,
		status,
		reviewerID,
		comment,
		reviewID,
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

	newState := `'draft'`
	if status == model.ReviewApproved {
		newState = `CASE WHEN publish_at IS NULL THEN 'published' ELSE 'scheduled' END`
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE chapter SET state = `+newState+`, updated_at = ?
		WHERE id = (SELECT chapter FROM chapter_review WHERE id = ?);`,
		time.Now().UTC(),
		reviewID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// EditComment replaces the comment on the decided review with ID reviewID;
// comment may be empty. The moderator with ID userID who edits it becomes
// the review's reviewer. The status and the chapter's state are left as
// they are. A pending review's comment cannot
// be edited, since deciding it sets the comment.
// It returns sql.ErrNoRows if there is no decided review with that ID.
func (r *ChapterReviewRepository) EditComment(ctx context.Context, reviewID int64, userID string, comment string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE chapter_review SET comment = ?, reviewer = ?
		WHERE id = ? AND status != 'pending';`,
		comment,
		userID,
		reviewID,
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

// Delete deletes the chapter review with ID reviewID. The
// chapter's state is left as it is, so deleting a pending review does not
// move a submitted chapter back to draft; that is up to the caller.
// It returns sql.ErrNoRows if there is no review with that ID.
func (r *ChapterReviewRepository) Delete(ctx context.Context, reviewID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		DELETE FROM chapter_review
		WHERE id = ?;`,
		reviewID,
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
