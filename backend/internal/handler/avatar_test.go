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

// URLs are signed locally, so this needs no network or real credentials.
func TestAvatar(t *testing.T) {
	r2, err := storage.NewR2Storage(context.Background(), "bucket", "account", "key", "secret")
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewAvatarHandler(r2, service.NewUserService(userRepo), "https://img.example.com")
	m := http.NewServeMux()
	m.Handle("POST /me/avatar/presign", tokens.Middleware(http.HandlerFunc(h.GeneratePresignURL)))
	m.Handle("PUT /me/avatar", tokens.Middleware(http.HandlerFunc(h.Save)))

	id, err := userRepo.Insert(context.Background(), "avatar_user", "12345678", "avatar@example.com")
	if err != nil {
		t.Fatal(err)
	}
	send := func(method, path, body, userID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if userID != "" {
			token, err := tokens.Generate(userID)
			if err != nil {
				t.Fatal(err)
			}
			req.AddCookie(tokens.SessionCookie(token))
		}
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, req)
		return rec
	}
	path := "/users/" + id + "/profile/" + id + ".png?"

	t.Run("presign", func(t *testing.T) {
		rec := send("POST", "/me/avatar/presign", `{"size":1000}`, id)
		var resp struct {
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("code = %d, err = %v", rec.Code, err)
		}
		if !strings.Contains(resp.URL, path) || resp.Headers["Content-Type"] != "image/png" || resp.Headers["Cache-Control"] == "" {
			t.Errorf("unexpected response: %+v", resp)
		}
	})

	t.Run("no avatar yet", func(t *testing.T) {
		token, err := tokens.Generate(id)
		if err != nil {
			t.Fatal(err)
		}
		if rec := do("GET", "/me", "", tokens.SessionCookie(token)); !strings.Contains(rec.Body.String(), `"avatar":""`) {
			t.Errorf("body = %s, want an empty avatar", rec.Body)
		}
	})

	t.Run("save", func(t *testing.T) {
		// A link in the body must be ignored.
		rec := send("PUT", "/me/avatar", `{"avatar":"https://evil.example.com/x.png"}`, id)
		var resp struct {
			Avatar string `json:"avatar"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("code = %d, err = %v", rec.Code, err)
		}
		if !strings.HasPrefix(resp.Avatar, "https://img.example.com"+path) {
			t.Errorf("avatar = %q", resp.Avatar)
		}
		u, err := userRepo.GetByUUID(context.Background(), id)
		if err != nil || "https://img.example.com/"+u.AvatarURL != resp.Avatar {
			t.Fatalf("stored avatar = %+v (err %v), want only the path of %q", u, err, resp.Avatar)
		}

		token, err := tokens.Generate(id)
		if err != nil {
			t.Fatal(err)
		}
		var me struct {
			Avatar string `json:"avatar"`
		}
		if err := json.NewDecoder(do("GET", "/me", "", tokens.SessionCookie(token)).Body).Decode(&me); err != nil || me.Avatar != resp.Avatar {
			t.Errorf("GET /me avatar = %q (err %v), want %q", me.Avatar, err, resp.Avatar)
		}
	})

	t.Run("errors", func(t *testing.T) {
		if rec := send("POST", "/me/avatar/presign", `{"size":1000,"type":"image/jpeg"}`, id); rec.Code != http.StatusBadRequest {
			t.Errorf("JPEG avatar: code = %d, want 400", rec.Code)
		}
		if rec := send("PUT", "/me/avatar", "", ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("save without login: code = %d, want 401", rec.Code)
		}
		if rec := send("PUT", "/me/avatar", "", "no-such-user"); rec.Code != http.StatusInternalServerError {
			t.Errorf("save for unknown user: code = %d, want 500", rec.Code)
		}
	})
}
