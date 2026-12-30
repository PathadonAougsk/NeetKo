package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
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

func TestAuthorReviewStatus(t *testing.T) {
	author, authorID := registerAs(t, "ReviewStatusAuthor")
	ctx := context.Background()
	id, err := novelRepo.Insert(ctx, authorID, "Review Status Novel", "desc", "")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		from model.ReviewStatus
		to   string
		code int
	}{
		{model.ReviewDraft, "pending", http.StatusOK},
		{model.ReviewRejected, "pending", http.StatusOK},
		{model.ReviewApproved, "approved", http.StatusOK}, // unchanged
		{model.ReviewDraft, "approved", http.StatusBadRequest},
		{model.ReviewPending, "approved", http.StatusBadRequest},
		{model.ReviewRejected, "approved", http.StatusBadRequest},
		{model.ReviewApproved, "pending", http.StatusBadRequest},
		{model.ReviewDraft, "nonsense", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+" to "+tt.to, func(t *testing.T) {
			if _, err := novelRepo.Edit(ctx, id, map[string]any{"ReviewStatus": tt.from}); err != nil {
				t.Fatal(err)
			}
			rec := do("PATCH", "/novel/"+id, `{"review_status":"`+tt.to+`"}`, author)
			if rec.Code != tt.code {
				t.Errorf("code = %d, want %d: %s", rec.Code, tt.code, rec.Body)
			}
			want := tt.from
			if tt.code == http.StatusOK {
				want = model.ReviewStatus(tt.to)
			}
			n, err := novelRepo.GetById(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if n.ReviewStatus != want {
				t.Errorf("status = %q, want %q", n.ReviewStatus, want)
			}
		})
	}
}

func TestDecideNovel(t *testing.T) {
	ctx := context.Background()
	author, authorID := registerAs(t, "DecideAuthor")
	mod, _ := registerAs(t, "DecideMod")
	if err := userRepo.Edit(ctx, "DecideMod", map[string]any{"Role": "moderator"}); err != nil {
		t.Fatal(err)
	}
	id, err := novelRepo.Insert(ctx, authorID, "Decide Novel", "desc", "")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		from   model.ReviewStatus
		to     string
		cookie *http.Cookie
		code   int
	}{
		{"approve", model.ReviewPending, "approved", mod, http.StatusOK},
		{"reject", model.ReviewPending, "rejected", mod, http.StatusOK},
		{"not a moderator", model.ReviewPending, "approved", author, http.StatusForbidden},
		{"bad decision", model.ReviewPending, "draft", mod, http.StatusBadRequest},
		{"still a draft", model.ReviewDraft, "approved", mod, http.StatusConflict},
		{"already approved", model.ReviewApproved, "rejected", mod, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := novelRepo.Edit(ctx, id, map[string]any{"ReviewStatus": tt.from}); err != nil {
				t.Fatal(err)
			}
			rec := do("PATCH", "/novel/review/"+id, `{"status":"`+tt.to+`"}`, tt.cookie)
			if rec.Code != tt.code {
				t.Errorf("code = %d, want %d: %s", rec.Code, tt.code, rec.Body)
			}
			want := tt.from
			if tt.code == http.StatusOK {
				want = model.ReviewStatus(tt.to)
			}
			n, err := novelRepo.GetById(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if n.ReviewStatus != want {
				t.Errorf("status = %q, want %q", n.ReviewStatus, want)
			}
		})
	}

	if rec := do("PATCH", "/novel/review/no-such-novel", `{"status":"approved"}`, mod); rec.Code != http.StatusNotFound {
		t.Errorf("unknown novel: code = %d, want 404", rec.Code)
	}
}

func TestNovelTags(t *testing.T) {
	ctx := context.Background()
	author, _ := registerAs(t, "NovelTagsAuthor")
	other, _ := registerAs(t, "NovelTagsOther")

	newTag := func(title string) string {
		id, err := tagRepo.Insert(ctx, title, false)
		if err != nil {
			t.Fatal(err)
		}
		return strconv.FormatInt(*id, 10)
	}
	b, a := newTag("NovelTags B"), newTag("NovelTags A")

	// check compares the author's only novel with the given title and tags.
	check := func(title, tags string) {
		t.Helper()
		var got []struct {
			Title string `json:"title"`
			Tags  []struct {
				Title string `json:"title"`
			} `json:"tags"`
		}
		rec := do("GET", "/me/novel", "", author)
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil || len(got) != 1 {
			t.Fatalf("got %d novels, want 1 (err %v)", len(got), err)
		}
		if got[0].Tags == nil {
			t.Error("tags = null, want a list")
		}
		titles := []string{}
		for _, tag := range got[0].Tags {
			titles = append(titles, strings.TrimPrefix(tag.Title, "NovelTags "))
		}
		if got[0].Title != title || strings.Join(titles, ",") != tags {
			t.Errorf("got %q with tags %q, want %q with %q", got[0].Title, titles, title, tags)
		}
	}

	// A bad tag must not leave a novel behind; check expects exactly one.
	for _, ids := range []string{`["999999"]`, `["x"]`} {
		if rec := do("POST", "/novel", `{"title":"Bad Tags","tag_ids":`+ids+`}`, author); rec.Code != http.StatusBadRequest {
			t.Errorf("insert with tags %s: code = %d, want 400", ids, rec.Code)
		}
	}

	rec := do("POST", "/novel", `{"title":"Tagged","tag_ids":["`+b+`","`+a+`","`+b+`"]}`, author)
	var resp struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("insert: code = %d, want 201 (err %v)", rec.Code, err)
	}
	check("Tagged", "A,B")

	steps := []struct {
		name, body  string
		as          *http.Cookie
		code        int
		title, tags string
	}{
		{"left out", `{"title":"Renamed"}`, author, http.StatusOK, "Renamed", "A,B"},
		{"replaced", `{"tag_ids":["` + b + `"]}`, author, http.StatusOK, "Renamed", "B"},
		{"no such tag", `{"title":"Not Saved","tag_ids":["` + a + `","999999"]}`, author, http.StatusBadRequest, "Renamed", "B"},
		{"invalid ID", `{"title":"Not Saved","tag_ids":["x"]}`, author, http.StatusBadRequest, "Renamed", "B"},
		{"not the author", `{"tag_ids":[]}`, other, http.StatusForbidden, "Renamed", "B"},
		{"emptied", `{"tag_ids":[]}`, author, http.StatusOK, "Renamed", ""},
	}
	for _, s := range steps {
		if rec := do("PATCH", "/novel/"+resp.ID, s.body, s.as); rec.Code != s.code {
			t.Errorf("%s: code = %d, want %d: %s", s.name, rec.Code, s.code, rec.Body)
		}
		check(s.title, s.tags)
	}
}
