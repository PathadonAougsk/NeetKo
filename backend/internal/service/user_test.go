package service_test

import (
	"context"
	"errors"
	"log"
	"neetneko/backend/internal/repository"
	"neetneko/backend/internal/service"
	"os"
	"path/filepath"
	"testing"
)

var UserService *service.UserService

// Shared with the other service tests, which build their own fixtures.
var (
	ChapterReviewService *service.ChapterReviewService
	ChapterRepo          *repository.ChapterRepository
	NovelRepo            *repository.NovelRepository
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run sets up a fresh database in a temp folder, so every run starts empty,
// then runs the tests. It is separate from TestMain so its defers run
// before os.Exit.
func run(m *testing.M) int {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "neetko-test-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	db, err := repository.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.PingContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	users := repository.NewUserRepository(db)
	novels := repository.NewNovelRepository(db)
	chapters := repository.NewChapterRepository(db)
	chapterReviews := repository.NewChapterReviewRepository(db)
	tags := repository.NewTagRepository(db)
	novelTags := repository.NewNovelTagRepository(db)
	readingProgress := repository.NewReadingProgressRepository(db)

	// Create Tables.
	tables := []struct {
		name   string
		create func(context.Context) error
	}{
		{"user", users.CreateTable},
		{"novel", novels.CreateTable},
		{"chapter", chapters.CreateTable},
		{"chapterReview", chapterReviews.CreateTable},
		{"tag", tags.CreateTable},
		{"novelTag", novelTags.CreateTable},
		{"readingProgress", readingProgress.CreateTable},
	}

	for _, v := range tables {
		err := v.create(ctx)
		if err != nil {
			log.Fatalf("create table %s: %v", v.name, err)
		}
	}

	UserService = service.NewUserService(users)
	ChapterReviewService = service.NewChapterReviewService(chapterReviews, chapters, novels)
	ChapterRepo = chapters
	NovelRepo = novels
	return m.Run()
}

func TestSimpleSignUp(t *testing.T) {
	ctx := context.Background()
	_, err := UserService.Register(ctx, "John", "12345678", "John@gmail.com")
	if err != nil {
		t.Error(err)
	}
}

func TestDuplicateUsername(t *testing.T) {
	ctx := context.Background()
	_, err := UserService.Register(ctx, "DuplicateUsername", "12345678", "dupusername1@gmail.com")
	if err != nil {
		t.Error(err)
	}

	_, err = UserService.Register(ctx, "DuplicateUsername", "12345678", "dupusername2@gmail.com")
	if !errors.Is(err, service.ErrUsernameTaken) {
		t.Error(err)
	}
}

func TestDuplicateEmail(t *testing.T) {
	ctx := context.Background()
	_, err := UserService.Register(ctx, "DuplicateEmail1", "12345678", "DupeEmail@gmail.com")
	if err != nil {
		t.Error(err)
	}

	_, err = UserService.Register(ctx, "DuplicateEmail2", "12345678", "DupeEmail@gmail.com")
	if !errors.Is(err, service.ErrEmailTaken) {
		t.Error(err)
	}
}

func TestSimpleLogin(t *testing.T) {
	ctx := context.Background()
	id, err := UserService.Register(ctx, "LoginUser", "12345678", "login@gmail.com")
	if err != nil {
		t.Fatal(err)
	}

	got, err := UserService.Login(ctx, "login@gmail.com", "12345678")
	if err != nil {
		t.Fatal(err)
	}
	if got != id {
		t.Errorf("Login returned ID %q, want %q", got, id)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	ctx := context.Background()
	if _, err := UserService.Register(ctx, "WrongPass", "12345678", "wrongpass@gmail.com"); err != nil {
		t.Fatal(err)
	}

	_, err := UserService.Login(ctx, "wrongpass@gmail.com", "nope")
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("err = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginUnknownEmail(t *testing.T) {
	_, err := UserService.Login(context.Background(), "ghost@gmail.com", "12345678")
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("err = %v, want ErrInvalidCredentials", err)
	}
}

func TestMeUnknownID(t *testing.T) {
	_, err := UserService.Me(context.Background(), "does-not-exist")
	if !errors.Is(err, service.ErrUserNotExist) {
		t.Errorf("err = %v, want ErrUserNotExist", err)
	}
}

func TestSimpleMe(t *testing.T) {
	ctx := context.Background()
	id, err := UserService.Register(ctx, "MeUser", "12345678", "me@gmail.com")
	if err != nil {
		t.Fatal(err)
	}

	u, err := UserService.Me(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if u.Username != "MeUser" {
		t.Errorf("Me returned username %q, want %q", u.Username, "MeUser")
	}
}
