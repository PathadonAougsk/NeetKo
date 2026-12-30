-- SQLite cannot change a CHECK in place, so the table is rebuilt. Foreign keys
-- must be off, or DROP TABLE would cascade to chapters, tags and progress. That
-- pragma does nothing inside a transaction, hence NO TRANSACTION.
-- +goose NO TRANSACTION

-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN;

CREATE TABLE novel_new (
	id text PRIMARY KEY,
	author text NOT NULL REFERENCES user(id) ON DELETE CASCADE,
	title text UNIQUE,
	description text,
	cover_url text,
	review_status text NOT NULL CHECK(review_status IN ('draft', 'pending', 'approved', 'rejected')) DEFAULT 'draft',
	hidden integer NOT NULL DEFAULT 0,
	publish_at datetime,
	created_at datetime NOT NULL,
	updated_at datetime NOT NULL,
	deleted_at datetime
);

INSERT INTO novel_new (id, author, title, description, cover_url, review_status,
	hidden, publish_at, created_at, updated_at, deleted_at)
SELECT id, author, title, description, cover_url, review_status,
	hidden, publish_at, created_at, updated_at, deleted_at
FROM novel;

DROP TABLE novel;
ALTER TABLE novel_new RENAME TO novel;

COMMIT;
PRAGMA foreign_keys = ON;

-- +goose Down
-- Drafts become pending, because the old CHECK does not allow draft.
PRAGMA foreign_keys = OFF;
BEGIN;

CREATE TABLE novel_new (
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

INSERT INTO novel_new (id, author, title, description, cover_url, review_status,
	hidden, publish_at, created_at, updated_at, deleted_at)
SELECT id, author, title, description, cover_url, CASE review_status WHEN 'draft' THEN 'pending' ELSE review_status END,
	hidden, publish_at, created_at, updated_at, deleted_at
FROM novel;

DROP TABLE novel;
ALTER TABLE novel_new RENAME TO novel;

COMMIT;
PRAGMA foreign_keys = ON;
