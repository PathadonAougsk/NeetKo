package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"neetneko/backend/internal/model"
)

func TestMyNovels(t *testing.T) {
	author, authorID := registerAs(t, "MyNovelsAuthor")
	ctx := context.Background()

	if rec := do("GET", "/me/novel", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("without login: code = %d, want 401", rec.Code)
	}
	if rec := do("GET", "/me/novel", "", author); strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("no novels: body = %s, want []", rec.Body)
	}

	// Title -> review status, and the label the author should see for it.
	statuses := map[string]model.ReviewStatus{
		"My Pending":  model.ReviewPending,
		"My Approved": model.ReviewApproved,
		"My Rejected": model.ReviewRejected,
	}
	want := map[string]string{
		"My Pending":  "Pending",
		"My Approved": "Published",
		"My Rejected": "Changes needed",
	}
	for title, status := range statuses {
		id, err := novelRepo.Insert(ctx, authorID, title, "desc", "")
		if err != nil {
			t.Fatal(err)
		}
		changes := map[string]any{"ReviewStatus": status, "Hidden": status == model.ReviewRejected}
		if _, err := novelRepo.Edit(ctx, id, changes); err != nil {
			t.Fatal(err)
		}
	}

	rec := do("GET", "/me/novel", "", author)
	var got []struct {
		Id      string   `json:"id"`
		Title   string   `json:"title"`
		Status  string   `json:"status"`
		Details []string `json:"details"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d novels, want %d", len(got), len(want))
	}
	for _, n := range got {
		if n.Id == "" || n.Status != want[n.Title] {
			t.Errorf("%q: id = %q, status = %q, want status %q", n.Title, n.Id, n.Status, want[n.Title])
		}
		if len(n.Details) == 0 || !strings.HasPrefix(n.Details[0], "Updated ") {
			t.Errorf("%q: details = %q, want an update date first", n.Title, n.Details)
		}
		hidden := len(n.Details) == 2 && n.Details[1] == "Hidden"
		if hidden != (n.Title == "My Rejected") {
			t.Errorf("%q: details = %q", n.Title, n.Details)
		}
	}
}

func TestInsertNovelCover(t *testing.T) {
	author, _ := registerAs(t, "InsertCoverAuthor")
	tests := []struct {
		name, body, cover string
	}{
		{"no cover", `{"title":"Insert No Cover","description":"d"}`, ""},
		{"null cover", `{"title":"Insert Null Cover","description":"d","cover_url":null}`, ""},
		{"with cover", `{"title":"Insert With Cover","description":"d","cover_url":"https://a.example.com/c.png"}`, "https://a.example.com/c.png"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do("POST", "/novel", tt.body, author)
			var resp struct {
				ID string `json:"id"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || rec.Code != http.StatusCreated {
				t.Fatalf("code = %d, want 201 (err %v)", rec.Code, err)
			}
			n, err := novelRepo.GetById(context.Background(), resp.ID)
			if err != nil {
				t.Fatal(err)
			}
			if n.CoverURL != tt.cover {
				t.Errorf("cover = %q, want %q", n.CoverURL, tt.cover)
			}
		})
	}
}
