package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

func TestChapterReviewFlow(t *testing.T) {
	ctx := context.Background()
	author, authorID := registerAs(t, "RevAuthor")
	reader, _ := registerAs(t, "RevReader")
	mod, modID := registerAs(t, "RevMod")
	if err := userRepo.Edit(ctx, "RevMod", map[string]any{"Role": "moderator"}); err != nil {
		t.Fatal(err)
	}

	novelID, err := novelRepo.Insert(ctx, authorID, "Review Test Novel", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	base := "/novel/" + novelID + "/chapter"
	do("POST", base, `{"episode":1,"title":"One","contents":"v1"}`, author)
	do("POST", base, `{"episode":2,"title":"Two","contents":"v2"}`, author)

	state := func(episode string) string {
		var c struct {
			State string `json:"state"`
		}
		json.NewDecoder(do("GET", base+"/"+episode, "").Body).Decode(&c)
		return c.State
	}

	// submit sends an episode to review and returns the review ID.
	submit := func(t *testing.T, episode string) string {
		t.Helper()
		rec := do("POST", base+"/"+episode+"/review", "", author)
		if rec.Code != http.StatusCreated {
			t.Fatalf("submit: code = %d, want 201; body: %s", rec.Code, rec.Body)
		}
		var resp struct {
			Id int64 `json:"id"`
		}
		json.NewDecoder(rec.Body).Decode(&resp)
		return strconv.FormatInt(resp.Id, 10)
	}

	var reviewOne string
	t.Run("submit", func(t *testing.T) {
		if rec := do("POST", base+"/1/review", "", reader); rec.Code != http.StatusForbidden {
			t.Errorf("not the author: code = %d, want 403", rec.Code)
		}
		if rec := do("POST", base+"/99/review", "", author); rec.Code != http.StatusNotFound {
			t.Errorf("missing episode: code = %d, want 404", rec.Code)
		}

		reviewOne = submit(t, "1")
		if s := state("1"); s != "submitted" {
			t.Errorf("state = %q, want submitted", s)
		}
		if rec := do("POST", base+"/1/review", "", author); rec.Code != http.StatusConflict {
			t.Errorf("submitted twice: code = %d, want 409", rec.Code)
		}
	})

	t.Run("moderators only", func(t *testing.T) {
		if rec := do("GET", "/review", "", reader); rec.Code != http.StatusForbidden {
			t.Errorf("list as reader: code = %d, want 403", rec.Code)
		}
		if rec := do("PATCH", "/review/"+reviewOne, `{"status":"approved"}`, author); rec.Code != http.StatusForbidden {
			t.Errorf("decide as author: code = %d, want 403", rec.Code)
		}
	})

	t.Run("list pending", func(t *testing.T) {
		rec := do("GET", "/review", "", mod)
		if rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		var list []struct {
			Id       int64  `json:"id"`
			Contents string `json:"contents"`
		}
		json.NewDecoder(rec.Body).Decode(&list)
		found := false
		for _, r := range list {
			if strconv.FormatInt(r.Id, 10) == reviewOne && r.Contents == "v1" {
				found = true
			}
		}
		if !found {
			t.Errorf("review %s with contents v1 not in pending list %+v", reviewOne, list)
		}

		if rec := do("GET", "/review?status=nope", "", mod); rec.Code != http.StatusBadRequest {
			t.Errorf("bad status: code = %d, want 400", rec.Code)
		}
	})

	t.Run("approve", func(t *testing.T) {
		if rec := do("PATCH", "/review/"+reviewOne, `{"status":"pending"}`, mod); rec.Code != http.StatusBadRequest {
			t.Errorf("decide pending: code = %d, want 400", rec.Code)
		}
		if rec := do("PATCH", "/review/"+reviewOne, `{"status":"approved","comment":"nice"}`, mod); rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200; body: %s", rec.Code, rec.Body)
		}
		if s := state("1"); s != "published" {
			t.Errorf("state = %q, want published", s)
		}
		if rec := do("PATCH", "/review/"+reviewOne, `{"status":"rejected"}`, mod); rec.Code != http.StatusNotFound {
			t.Errorf("decided twice: code = %d, want 404", rec.Code)
		}
	})

	t.Run("reject", func(t *testing.T) {
		id := submit(t, "2")
		if rec := do("PATCH", "/review/"+id, `{"status":"rejected","comment":"fix typos"}`, mod); rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		if s := state("2"); s != "draft" {
			t.Errorf("state = %q, want draft", s)
		}
	})

	t.Run("edit comment", func(t *testing.T) {
		path := "/review/" + reviewOne + "/comment"
		if rec := do("PATCH", path, `{"comment":"edited"}`, author); rec.Code != http.StatusForbidden {
			t.Errorf("as author: code = %d, want 403", rec.Code)
		}
		if rec := do("PATCH", path, `{"comment":"edited"}`, mod); rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200; body: %s", rec.Code, rec.Body)
		}

		rec := do("GET", "/review?status=approved", "", mod)
		var list []struct {
			Id         int64   `json:"id"`
			Comment    string  `json:"comment"`
			ReviewerId *string `json:"reviewer_id"`
		}
		json.NewDecoder(rec.Body).Decode(&list)
		found := false
		for _, r := range list {
			if strconv.FormatInt(r.Id, 10) == reviewOne {
				found = true
				if r.Comment != "edited" {
					t.Errorf("comment = %q, want edited", r.Comment)
				}
				if r.ReviewerId == nil || *r.ReviewerId != modID {
					t.Errorf("reviewer = %v, want %q", r.ReviewerId, modID)
				}
			}
		}
		if !found {
			t.Errorf("review %s not in approved list %+v", reviewOne, list)
		}

		pending := submit(t, "2") // episode 2 was rejected back to draft
		if rec := do("PATCH", "/review/"+pending+"/comment", `{"comment":"x"}`, mod); rec.Code != http.StatusNotFound {
			t.Errorf("pending review: code = %d, want 404", rec.Code)
		}
		if rec := do("PATCH", path, `not json`, mod); rec.Code != http.StatusBadRequest {
			t.Errorf("bad JSON: code = %d, want 400", rec.Code)
		}
	})

	t.Run("delete", func(t *testing.T) {
		if rec := do("DELETE", "/review/"+reviewOne, "", mod); rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		if rec := do("DELETE", "/review/"+reviewOne, "", mod); rec.Code != http.StatusNotFound {
			t.Errorf("deleted twice: code = %d, want 404", rec.Code)
		}
		if rec := do("DELETE", "/review/abc", "", mod); rec.Code != http.StatusBadRequest {
			t.Errorf("bad id: code = %d, want 400", rec.Code)
		}
	})
}
