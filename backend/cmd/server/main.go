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
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	ctx := context.Background()

	db, err := repository.Open("./Neetko.db")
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
	tokens := auth.NewTokenManager(secret, 10*time.Minute)
	userHandler := handler.NewUserHandler(userService, tokens)
	novelHandler := handler.NewNovelHandler(novelService, tokens)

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

	log.Fatal(http.ListenAndServe(":8080", mux))
}
