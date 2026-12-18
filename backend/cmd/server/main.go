package main

import (
	"context"
	"log"
	"neetneko/backend/internal/repository"
)

func main() {
	ctx := context.Background()

	db, err := repository.Open("./NeetNeko")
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
}
