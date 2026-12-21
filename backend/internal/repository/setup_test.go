package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// Shared repositories over one temp database, created fresh for every run.
var (
	testDB          *sql.DB
	users           *UserRepository
	novels          *NovelRepository
	chapters        *ChapterRepository
	chapterReviews  *ChapterReviewRepository
	tags            *TagRepository
	novelTags       *NovelTagRepository
	readingProgress *ReadingProgressRepository
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "neetko-repo-test-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	testDB, err = Open(filepath.Join(dir, "test.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer testDB.Close()

	users = NewUserRepository(testDB)
	novels = NewNovelRepository(testDB)
	chapters = NewChapterRepository(testDB)
	chapterReviews = NewChapterReviewRepository(testDB)
	tags = NewTagRepository(testDB)
	novelTags = NewNovelTagRepository(testDB)
	readingProgress = NewReadingProgressRepository(testDB)

	ctx := context.Background()
	for _, create := range []func(context.Context) error{
		users.CreateTable,
		novels.CreateTable,
		chapters.CreateTable,
		chapterReviews.CreateTable,
		tags.CreateTable,
		novelTags.CreateTable,
		readingProgress.CreateTable,
	} {
		if err := create(ctx); err != nil {
			log.Fatal(err)
		}
	}

	return m.Run()
}

var counter atomic.Int64

// uniq returns prefix plus a number never used before in this run, so tests
// don't collide on UNIQUE columns.
func uniq(prefix string) string {
	return fmt.Sprintf("%s%d", prefix, counter.Add(1))
}

// newUser inserts a user and returns its ID.
func newUser(t *testing.T) string {
	t.Helper()
	name := uniq("user")
	id, err := users.Insert(context.Background(), name, "12345678", name+"@gmail.com")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// newNovel inserts a novel by authorID and returns its ID.
func newNovel(t *testing.T, authorID string) string {
	t.Helper()
	id, err := novels.Insert(context.Background(), authorID, uniq("novel"), "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// newChapter inserts a draft chapter and returns its ID.
func newChapter(t *testing.T, novelID string, episode int) string {
	t.Helper()
	id, err := chapters.Insert(context.Background(), novelID, episode, uniq("chapter"), "contents")
	if err != nil {
		t.Fatal(err)
	}
	return *id
}
