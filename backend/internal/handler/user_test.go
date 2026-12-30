package handler_test

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/handler"
	"neetneko/backend/internal/repository"
	"neetneko/backend/internal/service"
)

var (
	tokens    *auth.TokenManager
	mux       *http.ServeMux
	novelRepo *repository.NovelRepository
	userRepo  *repository.UserRepository
	tagRepo   *repository.TagRepository
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run sets up a fresh database with the tables the handlers under test use,
// wires the handlers the same way main does, then runs the tests.
func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "neetko-handler-test-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	db, err := repository.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	users := repository.NewUserRepository(db)
	userRepo = users
	novelRepo = repository.NewNovelRepository(db)
	tagRepo = repository.NewTagRepository(db)
	novelTags := repository.NewNovelTagRepository(db)
	chapters := repository.NewChapterRepository(db)
	reviews := repository.NewChapterReviewRepository(db)
	progress := repository.NewReadingProgressRepository(db)
	for _, create := range []func(context.Context) error{
		users.CreateTable, novelRepo.CreateTable, chapters.CreateTable,
		reviews.CreateTable, progress.CreateTable, tagRepo.CreateTable, novelTags.CreateTable,
	} {
		if err := create(context.Background()); err != nil {
			log.Fatal(err)
		}
	}

	tokens = auth.NewTokenManager("test-secret", 10*time.Minute)
	h := handler.NewUserHandler(service.NewUserService(users), tokens, "https://img.example.com")

	mux = http.NewServeMux()
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("POST /login", h.Login)
	mux.Handle("POST /logout", tokens.Middleware(http.HandlerFunc(h.Logout)))
	mux.Handle("GET /me", tokens.Middleware(http.HandlerFunc(h.Me)))

	ch := handler.NewChapterHandler(service.NewChapterService(chapters, novelRepo))
	mux.HandleFunc("GET /novel/{id}/chapter", ch.GetAll)
	mux.HandleFunc("GET /novel/{id}/chapter/{episode}", ch.Get)
	mux.Handle("POST /novel/{id}/chapter", tokens.Middleware(http.HandlerFunc(ch.Insert)))
	mux.Handle("PATCH /novel/{id}/chapter/{episode}", tokens.Middleware(http.HandlerFunc(ch.Edit)))
	mux.Handle("DELETE /novel/{id}/chapter/{episode}", tokens.Middleware(http.HandlerFunc(ch.Delete)))

	moderator := auth.RequireRole(users, "moderator")
	rv := handler.NewChapterReviewHandler(service.NewChapterReviewService(reviews, chapters, novelRepo))
	mux.Handle("POST /novel/{id}/chapter/{episode}/review", tokens.Middleware(http.HandlerFunc(rv.Submit)))
	mux.Handle("GET /review", tokens.Middleware(moderator(http.HandlerFunc(rv.GetByStatus))))
	mux.Handle("PATCH /review/{id}", tokens.Middleware(moderator(http.HandlerFunc(rv.Decide))))
	mux.Handle("PATCH /review/{id}/comment", tokens.Middleware(moderator(http.HandlerFunc(rv.EditComment))))
	mux.Handle("DELETE /review/{id}", tokens.Middleware(moderator(http.HandlerFunc(rv.Delete))))

	rp := handler.NewReadingProgressHandler(service.NewReadingProgressService(progress, chapters))
	mux.Handle("PUT /novel/{id}/progress", tokens.Middleware(http.HandlerFunc(rp.Save)))
	mux.Handle("DELETE /novel/{id}/progress", tokens.Middleware(http.HandlerFunc(rp.Delete)))
	mux.Handle("GET /me/progress", tokens.Middleware(http.HandlerFunc(rp.GetMine)))

	nv := handler.NewNovelHandler(service.NewNovelService(novelRepo), tokens, "https://img.example.com")
	mux.Handle("GET /me/novel", tokens.Middleware(http.HandlerFunc(nv.GetByUUID)))
	mux.Handle("POST /novel", tokens.Middleware(http.HandlerFunc(nv.Insert)))
	mux.Handle("PATCH /novel/{id}", tokens.Middleware(http.HandlerFunc(nv.Edit)))
	mux.Handle("PATCH /novel/review/{id}", tokens.Middleware(moderator(http.HandlerFunc(nv.Decide))))

	return m.Run()
}

// do sends a request to the test mux and returns the recorded response.
func do(method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// sessionCookie returns the last SessionID cookie set, the one a browser
// would keep (the middleware refreshes it before a handler may clear it).
func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	var found *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "SessionID" {
			found = c
		}
	}
	return found
}

func TestSignUp(t *testing.T) {
	rec := do("POST", "/register", `{"username":"Alice","email":"alice@gmail.com","password":"12345678"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d, want 201; body: %s", rec.Code, rec.Body)
	}
	var resp handler.ResponseFileds
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || resp.Id == nil || *resp.Id == "" {
		t.Errorf("expected uuid in response, got %q (err %v)", rec.Body, err)
	}
}

func TestSignUpBadInput(t *testing.T) {
	cases := map[string]string{
		"invalid json":   `{not json`,
		"missing fields": `{"username":"NoEmail"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := do("POST", "/register", body); rec.Code != http.StatusBadRequest {
				t.Errorf("code = %d, want 400", rec.Code)
			}
		})
	}
}

func TestSignUpDuplicate(t *testing.T) {
	do("POST", "/register", `{"username":"Dup","email":"dup@gmail.com","password":"12345678"}`)
	rec := do("POST", "/register", `{"username":"Dup","email":"dup2@gmail.com","password":"12345678"}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("code = %d, want 409", rec.Code)
	}
}

func TestLogin(t *testing.T) {
	do("POST", "/register", `{"username":"Bob","email":"bob@gmail.com","password":"12345678"}`)

	t.Run("ok", func(t *testing.T) {
		rec := do("POST", "/login", `{"email":"bob@gmail.com","password":"12345678"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("code = %d, want 200", rec.Code)
		}
		if sessionCookie(rec) == nil {
			t.Error("no SessionID cookie set")
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		rec := do("POST", "/login", `{"email":"bob@gmail.com","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("code = %d, want 401", rec.Code)
		}
	})

	t.Run("unknown email", func(t *testing.T) {
		rec := do("POST", "/login", `{"email":"nobody@gmail.com","password":"12345678"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("code = %d, want 401", rec.Code)
		}
	})
}

func TestMe(t *testing.T) {
	do("POST", "/register", `{"username":"Carol","email":"carol@gmail.com","password":"12345678"}`)
	cookie := sessionCookie(do("POST", "/login", `{"email":"carol@gmail.com","password":"12345678"}`))
	if cookie == nil {
		t.Fatal("login did not set a cookie")
	}

	rec := do("GET", "/me", "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
	var me handler.ResponseMe
	if err := json.NewDecoder(rec.Body).Decode(&me); err != nil {
		t.Fatal(err)
	}
	if me.Username == nil || *me.Username != "Carol" {
		t.Errorf("username = %v, want Carol", me.Username)
	}
}

func TestMeWithoutLogin(t *testing.T) {
	if rec := do("GET", "/me", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("code = %d, want 401", rec.Code)
	}
}

func TestLogout(t *testing.T) {
	token, _ := tokens.Generate("any-user")
	rec := do("POST", "/logout", "", &http.Cookie{Name: "SessionID", Value: token})
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
	c := sessionCookie(rec)
	if c == nil || c.Value != "" {
		t.Errorf("expected SessionID cookie to be cleared, got %+v", c)
	}
}
