package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/handler"
	"neetneko/backend/internal/repository"
	"neetneko/backend/internal/service"
	"neetneko/backend/internal/storage"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

// deleteExpiredNovels permanently deletes novels whose 90 days are over, now
// and then once a day. It never returns, so run it in its own goroutine.
func deleteExpiredNovels(ctx context.Context, novels *service.NovelService) {
	for {
		if err := novels.DeleteExpired(ctx); err != nil {
			log.Printf("delete expired novels: %v", err)
		}
		time.Sleep(24 * time.Hour)
	}
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	ctx := context.Background()
	db, err := repository.Open("./database/Neetko.db")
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

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET is missing or too short")
	}

	userService := service.NewUserService(users)
	novelService := service.NewNovelService(novels)
	go deleteExpiredNovels(ctx, novelService)
	tagService := service.NewTagService(tags)
	chapterService := service.NewChapterService(chapters, novels)
	chapterReviewService := service.NewChapterReviewService(chapterReviews, chapters, novels)
	readingProgressService := service.NewReadingProgressService(readingProgress, chapters)

	tokens := auth.NewTokenManager(secret, 1*time.Hour)
	mod := auth.RequireRole(users, "community_manager")
	moderator := auth.RequireRole(users, "moderator")

	// The public address of the R2 bucket, e.g. https://pub-xxxx.r2.dev
	publicURL := strings.TrimSuffix(os.Getenv("R2_PUBLIC_URL"), "/")

	userHandler := handler.NewUserHandler(userService, tokens, publicURL)
	novelHandler := handler.NewNovelHandler(novelService, tokens, publicURL)
	tagHandler := handler.NewTagHandler(tagService, tokens)
	chapterHandler := handler.NewChapterHandler(chapterService)
	chapterReviewHandler := handler.NewChapterReviewHandler(chapterReviewService)
	readingProgressHandler := handler.NewReadingProgressHandler(readingProgressService)
	healthHandler := handler.NewHealthHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)
	mux.Handle("POST /logout", tokens.Middleware(http.HandlerFunc(userHandler.Logout)))
	mux.Handle("GET /me", tokens.Middleware(http.HandlerFunc(userHandler.Me)))
	mux.Handle("POST /novel", tokens.Middleware(http.HandlerFunc(novelHandler.Insert)))
	mux.HandleFunc("GET /novel/search", novelHandler.GetByTitle)
	mux.HandleFunc("GET /novel/by-tag", novelHandler.GetByTag)
	mux.Handle("PATCH /novel/{id}", tokens.Middleware(http.HandlerFunc(novelHandler.Edit)))
	mux.Handle("DELETE /novel/{id}", tokens.Middleware(http.HandlerFunc(novelHandler.Delete)))
	// PATCH, because POST and PUT here conflict with the /novel/{id}/... routes.
	mux.Handle("PATCH /novel/restore/{id}", tokens.Middleware(http.HandlerFunc(novelHandler.Restore)))
	mux.Handle("PATCH /novel/review/{id}", tokens.Middleware(moderator(http.HandlerFunc(novelHandler.Decide))))
	mux.HandleFunc("GET /novel/{id}/chapter", chapterHandler.GetAll)
	mux.HandleFunc("GET /novel/{id}/chapter/{episode}", chapterHandler.Get)
	mux.Handle("POST /novel/{id}/chapter", tokens.Middleware(http.HandlerFunc(chapterHandler.Insert)))
	mux.Handle("PATCH /novel/{id}/chapter/{episode}", tokens.Middleware(http.HandlerFunc(chapterHandler.Edit)))
	mux.Handle("DELETE /novel/{id}/chapter/{episode}", tokens.Middleware(http.HandlerFunc(chapterHandler.Delete)))
	mux.Handle("POST /novel/{id}/chapter/{episode}/review", tokens.Middleware(http.HandlerFunc(chapterReviewHandler.Submit)))
	mux.Handle("GET /review", tokens.Middleware(moderator(http.HandlerFunc(chapterReviewHandler.GetByStatus))))
	mux.Handle("PATCH /review/{id}", tokens.Middleware(moderator(http.HandlerFunc(chapterReviewHandler.Decide))))
	mux.Handle("PATCH /review/{id}/comment", tokens.Middleware(moderator(http.HandlerFunc(chapterReviewHandler.EditComment))))
	mux.Handle("DELETE /review/{id}", tokens.Middleware(moderator(http.HandlerFunc(chapterReviewHandler.Delete))))
	mux.Handle("PUT /novel/{id}/progress", tokens.Middleware(http.HandlerFunc(readingProgressHandler.Save)))
	mux.Handle("DELETE /novel/{id}/progress", tokens.Middleware(http.HandlerFunc(readingProgressHandler.Delete)))
	mux.Handle("GET /me/progress", tokens.Middleware(http.HandlerFunc(readingProgressHandler.GetMine)))
	mux.Handle("GET /me/novel", tokens.Middleware(http.HandlerFunc(novelHandler.GetByUUID)))
	mux.Handle("GET /tag", tokens.Middleware(http.HandlerFunc(tagHandler.GetAll)))
	mux.Handle("POST /tag", tokens.Middleware(mod(http.HandlerFunc(tagHandler.Insert))))
	mux.Handle("PATCH /tag/{id}", tokens.Middleware(mod(http.HandlerFunc(tagHandler.Edit))))
	mux.Handle("DELETE /tag/{id}", tokens.Middleware(mod(http.HandlerFunc(tagHandler.Delete))))

	// Avatars and covers need R2. Without its settings the rest of the server still runs.
	bucket, accountID := os.Getenv("BUCKET_NAME"), os.Getenv("ACCOUNT_ID")
	keyID, keySecret := os.Getenv("ACCESS_KEY_ID"), os.Getenv("ACCESS_KEY_SECRET")
	if bucket == "" || accountID == "" || keyID == "" || keySecret == "" || publicURL == "" {
		log.Print("avatar and cover uploads are off: set BUCKET_NAME, ACCOUNT_ID, ACCESS_KEY_ID, ACCESS_KEY_SECRET and R2_PUBLIC_URL")
	} else {
		r2, err := storage.NewR2Storage(ctx, bucket, accountID, keyID, keySecret)
		if err != nil {
			log.Fatalf("set up R2: %v", err)
		}
		avatarHandler := handler.NewAvatarHandler(r2, userService, publicURL)
		mux.Handle("POST /me/avatar/presign", tokens.Middleware(http.HandlerFunc(avatarHandler.GeneratePresignURL)))
		mux.Handle("PUT /me/avatar", tokens.Middleware(http.HandlerFunc(avatarHandler.Save)))

		coverHandler := handler.NewCoverHandler(r2, novelService, publicURL)
		mux.Handle("POST /novel/{id}/cover/presign", tokens.Middleware(http.HandlerFunc(coverHandler.GeneratePresignURL)))
		mux.Handle("PUT /novel/{id}/cover", tokens.Middleware(http.HandlerFunc(coverHandler.Save)))
	}

	mux.Handle("GET /health", healthHandler.HealthCheck())

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowCredentials: true,
		Debug:            true,
	})

	log.Fatal(http.ListenAndServe(":8080", c.Handler(mux)))
}
