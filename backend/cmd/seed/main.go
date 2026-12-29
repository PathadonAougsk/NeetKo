// Command seed fills a development database with sample data.
//
// Run it by hand from the backend folder: go run ./cmd/seed
// Never run it on production: every sample account has the same known password.
// Running it again does not duplicate or overwrite rows.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"neetneko/backend/internal/model"
	"neetneko/backend/internal/repository"
)

const password = "password123"

type seedUser struct {
	username string
	role     model.Role
	bio      string
}

type seedChapter struct {
	title string
	state model.ChapterState
	// rejected is the reviewer's comment. Set it on a draft that was sent back.
	rejected string
}

type seedNovel struct {
	author      string
	title       string
	description string
	status      model.ReviewStatus
	hidden      bool
	tags        []string
	chapters    []seedChapter
}

var users = []seedUser{
	{"mira_vale", model.RoleUser, "Writes slow-burn fantasy and too many maps."},
	{"tomas_reed", model.RoleUser, "Mysteries, mostly set in the rain."},
	{"june_okafor", model.RoleUser, "Science fiction and comedy, sometimes both."},
	{"demo_reader", model.RoleUser, "Here to read."},
	{"demo_moderator", model.RoleModerator, "Reviews submitted chapters."},
}

var tags = []model.Tag{
	model.NewTag("Fantasy", false),
	model.NewTag("Romance", false),
	model.NewTag("Mystery", false),
	model.NewTag("Science Fiction", false),
	model.NewTag("Horror", false),
	model.NewTag("Comedy", false),
	model.NewTag("Adventure", false),
	model.NewTag("Slice of Life", false),
	model.NewTag("Drama", false),
	model.NewTag("Mature", true),
}

const (
	draft     = model.ChapterDraft
	submitted = model.ChapterSubmitted
	scheduled = model.ChapterScheduled
	published = model.ChapterPublished
)

var novels = []seedNovel{
	{"mira_vale", "The Cartographer's Oath", "A mapmaker discovers that every place she draws becomes real, and that someone has been erasing the places she loves.",
		model.ReviewApproved, false, []string{"Fantasy", "Adventure"}, []seedChapter{
			{"Ink and Salt", published, ""}, {"The Missing Harbour", published, ""}, {"A Road Nobody Drew", published, ""}, {"The Blank Page", scheduled, ""}, {"North of Nowhere", draft, ""}}},
	{"mira_vale", "Letters to the Winter King", "Every year the village sends a letter to the king in the ice. This year, he writes back.",
		model.ReviewApproved, false, []string{"Fantasy", "Romance"}, []seedChapter{
			{"The First Reply", published, ""}, {"Thaw", published, ""}, {"What the Ice Keeps", submitted, ""}}},
	{"mira_vale", "A Garden for Small Gods", "Retired deities need somewhere quiet to live. Ana has a spare greenhouse.",
		model.ReviewPending, false, []string{"Fantasy", "Slice of Life"}, []seedChapter{
			{"The God of Lost Buttons", submitted, ""}, {"Watering Day", draft, ""}}},
	{"tomas_reed", "Last Train to Harrow Street", "A night conductor finds the same passenger dead on three different trains.",
		model.ReviewApproved, false, []string{"Mystery", "Drama"}, []seedChapter{
			{"The 11:52", published, ""}, {"Carriage Four", published, ""}, {"A Ticket Punched Twice", published, ""}, {"End of the Line", draft, "The reveal contradicts chapter 2, where the door was locked. Please fix it and submit again."}}},
	{"tomas_reed", "The House That Counted", "The house on Elm Row adds one room for each guest who does not leave.",
		model.ReviewApproved, true, []string{"Horror", "Mystery", "Mature"}, []seedChapter{
			{"Eleven Rooms", published, ""}, {"Twelve Rooms", published, ""}}},
	{"tomas_reed", "Untitled Detective Project", "Notes for a detective story.",
		model.ReviewRejected, false, []string{"Mystery"}, []seedChapter{
			{"Notes", draft, "This reads as an outline rather than a chapter. Submit it once it is written out."}, {"More Notes", draft, ""}}},
	{"june_okafor", "Customer Support for Dying Stars", "When a sun is about to go out, someone has to answer the phone.",
		model.ReviewApproved, false, []string{"Science Fiction", "Comedy"}, []seedChapter{
			{"Please Hold", published, ""}, {"Have You Tried Turning It Off", published, ""}, {"Escalation", scheduled, ""}}},
	{"june_okafor", "Orbit Cafe", "The only coffee shop on a mining station, and the people who keep it open.",
		model.ReviewPending, false, []string{"Science Fiction", "Slice of Life", "Romance"}, []seedChapter{
			{"Opening Shift", submitted, ""}, {"The Regular", draft, ""}}},
}

// progress is how far demo_reader has read: novel title to episode.
var progress = map[string]int{
	"The Cartographer's Oath":     2,
	"Last Train to Harrow Street": 1,
}

// seedID returns a fixed ID shaped like a UUID v4, so each run finds the same rows.
func seedID(kind, n int) string {
	return fmt.Sprintf("5eed%04x-0000-4000-8000-%012x", kind, n)
}

func contents(novel seedNovel, ch seedChapter) string {
	return strings.Join([]string{
		fmt.Sprintf("This is sample text for \"%s\", a chapter of %s.", ch.title, novel.title),
		novel.description,
		"The rain had stopped by the time anyone thought to look outside. What was left of the evening lay in puddles along the road, each one holding a slightly different sky.",
		"\"You're late,\" said a voice from the doorway. It did not sound angry. It sounded as if it had been waiting for a very long time, and had grown used to it.",
	}, "\n\n")
}

func seed(ctx context.Context, tx *sql.Tx) error {
	now := time.Now().UTC()

	// insert reports whether a new row was added.
	insert := func(query string, args ...any) (bool, error) {
		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		return n > 0, err
	}

	hash, err := model.HashPassword(password)
	if err != nil {
		return err
	}
	userIDs := map[string]string{}
	for i, u := range users {
		id := seedID(1, i+1)
		userIDs[u.username] = id
		if _, err := insert(`
			INSERT INTO user (id, email, password, username, avatar_url, bio, role, created_at, updated_at)
			VALUES (?, ?, ?, ?, '', ?, ?, ?, ?) ON CONFLICT (id) DO NOTHING`,
			id, u.username+"@example.com", hash, u.username, u.bio, u.role, now, now); err != nil {
			return fmt.Errorf("user %s: %w", u.username, err)
		}
	}

	for _, t := range tags {
		if _, err := insert(`INSERT INTO tag (title, nsfw) VALUES (?, ?) ON CONFLICT (title) DO NOTHING`,
			t.Title, t.ConvertNSFWToInt()); err != nil {
			return fmt.Errorf("tag %s: %w", t.Title, err)
		}
	}

	for i, n := range novels {
		novelID := seedID(2, i+1)
		created := now.AddDate(0, 0, -30+i)
		added, err := insert(`
			INSERT INTO novel (id, author, title, description, cover_url, review_status, hidden, created_at, updated_at)
			VALUES (?, ?, ?, ?, '', ?, ?, ?, ?) ON CONFLICT (id) DO NOTHING`,
			novelID, userIDs[n.author], n.title, n.description, n.status, n.hidden, created, created)
		if err != nil {
			return fmt.Errorf("novel %s: %w", n.title, err)
		}
		if !added {
			continue // seeded before, so leave it and its chapters alone
		}

		for _, title := range n.tags {
			if _, err := insert(`INSERT INTO novel_tag (novel, tag) SELECT ?, id FROM tag WHERE title = ?`, novelID, title); err != nil {
				return fmt.Errorf("tag %s on %s: %w", title, n.title, err)
			}
		}

		for j, ch := range n.chapters {
			episode := j + 1
			chapterID := seedID(3, (i+1)*100+episode)
			at := created.AddDate(0, 0, j)
			text := contents(n, ch)
			var publishAt *time.Time
			switch ch.state {
			case scheduled:
				t := now.AddDate(0, 0, 7)
				publishAt = &t
			case published:
				publishAt = &at
			}
			if _, err := insert(`
				INSERT INTO chapter (id, novel, episode, title, contents, state, publish_at, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				chapterID, novelID, episode, ch.title, text, ch.state, publishAt, at, at); err != nil {
				return fmt.Errorf("chapter %s: %w", ch.title, err)
			}

			var status model.ReviewStatus
			var comment string
			var reviewer any = userIDs["demo_moderator"]
			switch {
			case ch.state == submitted:
				status, reviewer = model.ReviewPending, nil
			case ch.rejected != "":
				status, comment = model.ReviewRejected, ch.rejected
			case ch.state == published || ch.state == scheduled:
				status, comment = model.ReviewApproved, "Looks good."
			default:
				continue // a draft that was never submitted has no review
			}
			if _, err := insert(`
				INSERT INTO chapter_review (chapter, status, contents, comment, reviewer, created_at)
				VALUES (?, ?, ?, ?, ?, ?)`, chapterID, status, text, comment, reviewer, at); err != nil {
				return fmt.Errorf("review of %s: %w", ch.title, err)
			}
		}

		if episode, ok := progress[n.title]; ok {
			if _, err := insert(`INSERT INTO reading_progress (user, novel, chapter, updated_at) VALUES (?, ?, ?, ?)`,
				userIDs["demo_reader"], novelID, seedID(3, (i+1)*100+episode), now); err != nil {
				return fmt.Errorf("progress in %s: %w", n.title, err)
			}
		}
	}
	return nil
}

func main() {
	path := flag.String("db", "./database/Neetko.db", "database file, already created by the server")
	flag.Parse()

	if _, err := os.Stat(*path); err != nil {
		log.Fatalf("start the server once so it creates the database: %v", err)
	}
	db, err := repository.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback()
	if err := seed(ctx, tx); err != nil {
		tx.Rollback()
		log.Fatalf("nothing was seeded: %v", err)
	}
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Seeded %s. Log in as mira_vale@example.com with password %s\n", *path, password)
}
