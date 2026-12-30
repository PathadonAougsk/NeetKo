package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"neetneko/backend/internal/handler"
	"neetneko/backend/internal/service"
	"neetneko/backend/internal/storage"
)

func TestCover(t *testing.T) {
	ctx := context.Background()
	author, authorID := registerAs(t, "CoverAuthor")
	other, _ := registerAs(t, "CoverOther")

	newMux := func(secret string) *http.ServeMux {
		r2, err := storage.NewR2Storage(ctx, "bucket", "account", "key", secret)
		if err != nil {
			t.Fatal(err)
		}
		h := handler.NewCoverHandler(r2, service.NewNovelService(novelRepo), "https://img.example.com")
		m := http.NewServeMux()
		m.Handle("POST /novel/{id}/cover/presign", tokens.Middleware(http.HandlerFunc(h.GeneratePresignURL)))
		m.Handle("PUT /novel/{id}/cover", tokens.Middleware(http.HandlerFunc(h.Save)))
		return m
	}
	m, broken := newMux("secret"), newMux("") // nothing can be signed without a secret

	send := func(m *http.ServeMux, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, req)
		return rec
	}

	var ids []string
	for title, cover := range map[string]string{"Cover A": "", "Cover B": "https://other.example.com/b.png"} {
		id, err := novelRepo.Insert(ctx, authorID, title, "desc", cover)
		if err != nil {
			t.Fatal(err)
		}
		if title == "Cover A" {
			ids = append([]string{id}, ids...)
		} else {
			ids = append(ids, id)
		}
	}
	base := "/novel/" + ids[0] + "/cover"
	key := "/novels/" + ids[0] + "/cover/" + ids[0] + "?"

	t.Run("errors", func(t *testing.T) {
		tests := []struct {
			name   string
			m      *http.ServeMux
			method string
			path   string
			body   string
			cookie *http.Cookie
			code   int
		}{
			{"presign without login", m, "POST", base + "/presign", `{"size":1000}`, nil, 401},
			{"presign by another user", m, "POST", base + "/presign", `{"size":1000}`, other, 403},
			{"presign unknown novel", m, "POST", "/novel/nope/cover/presign", `{"size":1000}`, author, 404},
			{"presign empty file", m, "POST", base + "/presign", `{"size":0}`, author, 400},
			{"presign too big", m, "POST", base + "/presign", `{"size":2097153}`, author, 400},
			{"presign unsupported type", m, "POST", base + "/presign", `{"size":1000,"type":"text/html"}`, author, 400},
			{"presign signing fails", broken, "POST", base + "/presign", `{"size":1000}`, author, 500},
			{"save without login", m, "PUT", base, "", nil, 401},
			{"save by another user", m, "PUT", base, "", other, 403},
			{"save unknown novel", m, "PUT", "/novel/nope/cover", "", author, 404},
		}
		for _, tt := range tests {
			if rec := send(tt.m, tt.method, tt.path, tt.body, tt.cookie); rec.Code != tt.code {
				t.Errorf("%s: code = %d, want %d; body: %s", tt.name, rec.Code, tt.code, rec.Body)
			}
		}
	})

	t.Run("presign", func(t *testing.T) {
		for _, typ := range []string{"image/png", "image/jpeg"} {
			rec := send(m, "POST", base+"/presign", `{"size":1000,"type":"`+typ+`"}`, author)
			var resp struct {
				URL     string            `json:"url"`
				Headers map[string]string `json:"headers"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || rec.Code != http.StatusOK {
				t.Fatalf("%s: code = %d, err = %v", typ, rec.Code, err)
			}
			if !strings.Contains(resp.URL, key) {
				t.Errorf("%s: url = %q, want it to contain %q", typ, resp.URL, key)
			}
			if got := resp.Headers["Content-Type"]; got != typ {
				t.Errorf("Content-Type = %q, want %q", got, typ)
			}
		}
	})

	t.Run("save", func(t *testing.T) {
		rec := send(m, "PUT", base, "", author)
		var resp struct {
			CoverURL string `json:"cover_url"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("code = %d, err = %v", rec.Code, err)
		}
		if !strings.HasPrefix(resp.CoverURL, "https://img.example.com"+key) {
			t.Errorf("cover_url = %q", resp.CoverURL)
		}

		// The list has the full address too, and the other novel keeps its own.
		var novels []struct {
			ID       string `json:"id"`
			CoverURL string `json:"cover_url"`
		}
		if err := json.NewDecoder(do("GET", "/me/novel", "", author).Body).Decode(&novels); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{ids[0]: resp.CoverURL, ids[1]: "https://other.example.com/b.png"}
		if len(novels) != len(want) {
			t.Fatalf("got %d novels, want %d", len(novels), len(want))
		}
		for _, n := range novels {
			if n.CoverURL != want[n.ID] {
				t.Errorf("novel %s: cover_url = %q, want %q", n.ID, n.CoverURL, want[n.ID])
			}
		}
	})
}
