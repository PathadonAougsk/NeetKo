package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestReadingProgressFlow(t *testing.T) {
	author, authorID := registerAs(t, "ProgAuthor")
	reader, _ := registerAs(t, "ProgReader")

	novelID, err := novelRepo.Insert(context.Background(), authorID, "Progress Test Novel", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	do("POST", "/novel/"+novelID+"/chapter", `{"episode":1,"title":"One"}`, author)
	do("POST", "/novel/"+novelID+"/chapter", `{"episode":2,"title":"Two"}`, author)
	path := "/novel/" + novelID + "/progress"

	chapterID := func(episode string) string {
		var c struct {
			Id string `json:"id"`
		}
		json.NewDecoder(do("GET", "/novel/"+novelID+"/chapter/"+episode, "").Body).Decode(&c)
		return c.Id
	}

	mine := func(t *testing.T) []struct {
		NovelId   string `json:"novel_id"`
		ChapterId string `json:"chapter_id"`
	} {
		t.Helper()
		rec := do("GET", "/me/progress", "", reader)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /me/progress: code = %d, want 200", rec.Code)
		}
		var list []struct {
			NovelId   string `json:"novel_id"`
			ChapterId string `json:"chapter_id"`
		}
		json.NewDecoder(rec.Body).Decode(&list)
		return list
	}

	t.Run("needs login", func(t *testing.T) {
		if rec := do("PUT", path, `{"episode":1}`); rec.Code != http.StatusUnauthorized {
			t.Errorf("code = %d, want 401", rec.Code)
		}
	})

	t.Run("first save then move forward", func(t *testing.T) {
		if rec := do("PUT", path, `{"episode":1}`, reader); rec.Code != http.StatusOK {
			t.Fatalf("first save: code = %d, want 200; body: %s", rec.Code, rec.Body)
		}
		if rec := do("PUT", path, `{"episode":2}`, reader); rec.Code != http.StatusOK {
			t.Fatalf("second save: code = %d, want 200; body: %s", rec.Code, rec.Body)
		}

		list := mine(t)
		if len(list) != 1 || list[0].NovelId != novelID || list[0].ChapterId != chapterID("2") {
			t.Errorf("got %+v, want one entry at episode 2", list)
		}
	})

	t.Run("missing episode", func(t *testing.T) {
		if rec := do("PUT", path, `{"episode":99}`, reader); rec.Code != http.StatusNotFound {
			t.Errorf("code = %d, want 404", rec.Code)
		}
	})

	t.Run("delete", func(t *testing.T) {
		if rec := do("DELETE", path, "", reader); rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		if list := mine(t); len(list) != 0 {
			t.Errorf("progress still there: %+v", list)
		}
		if rec := do("DELETE", path, "", reader); rec.Code != http.StatusNotFound {
			t.Errorf("deleted twice: code = %d, want 404", rec.Code)
		}
	})
}
