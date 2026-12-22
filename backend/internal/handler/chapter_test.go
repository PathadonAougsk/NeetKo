package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"neetneko/backend/internal/handler"
)

// registerAs signs up a user and returns a session cookie for them and their ID.
func registerAs(t *testing.T, name string) (*http.Cookie, string) {
	t.Helper()
	rec := do("POST", "/register", `{"username":"`+name+`","email":"`+name+`@gmail.com","password":"12345678"}`)
	var resp handler.ResponseFileds
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || resp.Id == nil {
		t.Fatalf("register %s: code %d, body %s", name, rec.Code, rec.Body)
	}
	token, err := tokens.Generate(*resp.Id)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: "SessionID", Value: token}, *resp.Id
}

func TestChapterFlow(t *testing.T) {
	author, authorID := registerAs(t, "ChapAuthor")
	other, _ := registerAs(t, "ChapOther")

	novelID, err := novelRepo.Insert(context.Background(), authorID, "Chapter Test Novel", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	base := "/novel/" + novelID + "/chapter"

	t.Run("insert", func(t *testing.T) {
		rec := do("POST", base, `{"episode":1,"title":"One","contents":"hello"}`, author)
		if rec.Code != http.StatusCreated {
			t.Fatalf("code = %d, want 201; body: %s", rec.Code, rec.Body)
		}
	})

	t.Run("insert rejects", func(t *testing.T) {
		cases := []struct {
			name   string
			path   string
			body   string
			cookie *http.Cookie
			want   int
		}{
			{"not logged in", base, `{"episode":2,"title":"x"}`, nil, http.StatusUnauthorized},
			{"not the author", base, `{"episode":2,"title":"x"}`, other, http.StatusForbidden},
			{"duplicate episode", base, `{"episode":1,"title":"x"}`, author, http.StatusConflict},
			{"episode zero", base, `{"episode":0,"title":"x"}`, author, http.StatusBadRequest},
			{"empty title", base, `{"episode":2,"title":"  "}`, author, http.StatusBadRequest},
			{"unknown novel", "/novel/missing/chapter", `{"episode":1,"title":"x"}`, author, http.StatusNotFound},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				var cookies []*http.Cookie
				if c.cookie != nil {
					cookies = append(cookies, c.cookie)
				}
				if rec := do("POST", c.path, c.body, cookies...); rec.Code != c.want {
					t.Errorf("code = %d, want %d; body: %s", rec.Code, c.want, rec.Body)
				}
			})
		}
	})

	t.Run("get", func(t *testing.T) {
		rec := do("GET", base+"/1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		var c struct {
			Title    string `json:"title"`
			Contents string `json:"contents"`
			State    string `json:"state"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&c); err != nil {
			t.Fatal(err)
		}
		if c.Title != "One" || c.Contents != "hello" || c.State != "draft" {
			t.Errorf("got %+v", c)
		}

		if rec := do("GET", base+"/99", ""); rec.Code != http.StatusNotFound {
			t.Errorf("missing episode: code = %d, want 404", rec.Code)
		}
		if rec := do("GET", base+"/abc", ""); rec.Code != http.StatusBadRequest {
			t.Errorf("bad episode: code = %d, want 400", rec.Code)
		}
	})

	t.Run("edit", func(t *testing.T) {
		if rec := do("PATCH", base+"/1", `{"title":"x"}`, other); rec.Code != http.StatusForbidden {
			t.Errorf("not the author: code = %d, want 403", rec.Code)
		}
		if rec := do("PATCH", base+"/1", `{}`, author); rec.Code != http.StatusBadRequest {
			t.Errorf("nothing to change: code = %d, want 400", rec.Code)
		}
		if rec := do("PATCH", base+"/99", `{"title":"x"}`, author); rec.Code != http.StatusNotFound {
			t.Errorf("missing episode: code = %d, want 404", rec.Code)
		}

		rec := do("PATCH", base+"/1", `{"title":"Uno","episode":3}`, author)
		if rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200; body: %s", rec.Code, rec.Body)
		}
		if rec := do("GET", base+"/3", ""); rec.Code != http.StatusOK {
			t.Errorf("chapter not found at its new episode: code = %d", rec.Code)
		}
	})

	t.Run("get all", func(t *testing.T) {
		do("POST", base, `{"episode":1,"title":"First"}`, author)

		rec := do("GET", base, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		var list []struct {
			Episode int    `json:"episode"`
			Title   string `json:"title"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
			t.Fatal(err)
		}
		if len(list) != 2 || list[0].Episode != 1 || list[1].Title != "Uno" {
			t.Errorf("got %+v, want episodes 1 then 3", list)
		}

		if rec := do("GET", "/novel/missing/chapter", ""); rec.Code != http.StatusNotFound {
			t.Errorf("unknown novel: code = %d, want 404", rec.Code)
		}
	})

	t.Run("delete", func(t *testing.T) {
		if rec := do("DELETE", base+"/3", "", other); rec.Code != http.StatusForbidden {
			t.Errorf("not the author: code = %d, want 403", rec.Code)
		}
		if rec := do("DELETE", base+"/3", "", author); rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		if rec := do("DELETE", base+"/3", "", author); rec.Code != http.StatusNotFound {
			t.Errorf("deleted twice: code = %d, want 404", rec.Code)
		}
	})
}
