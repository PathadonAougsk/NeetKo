package handler

import (
	"encoding/json"
	"errors"
	"log"
	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/service"
	"net/http"
	"time"

	"github.com/mattn/go-sqlite3"
)

type UserHandler struct {
	services  *service.UserService
	token     *auth.TokenManager
	publicURL string
}

// NewUserHandler returns a UserHandler that uses users for account logic
// and token to issue session cookies. publicURL is the bucket's public address,
// put in front of saved avatar paths.
func NewUserHandler(users *service.UserService, token *auth.TokenManager, publicURL string) *UserHandler {
	return &UserHandler{services: users, token: token, publicURL: publicURL}
}

type AcceptableFields struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Password *string `json:"password"`
	Avatar   *string `json:"avatar"`
	Bio      *string `json:"bio"`
	Role     *string `json:"role"`
}

type ResponseMe struct {
	Id       *string `json:"id"`
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Avatar   *string `json:"avatar"`
	Bio      *string `json:"bio"`
	Role     *string `json:"role"`
}

type ResponseFileds struct {
	Id *string `json:"uuid"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

// Register handles POST /register. It expects username, email and password,
// and answers 201 with the new user's uuid, 400 for bad or missing input,
// or 409 if the username or email is taken.
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var user AcceptableFields
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if user.Username == nil || user.Email == nil || user.Password == nil {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	id, err := h.services.Register(r.Context(), *user.Username, *user.Password, *user.Email)
	switch {
	case errors.Is(err, service.ErrUsernameTaken):
		http.Error(w, "Username has already been taken!", http.StatusConflict)
		return
	case errors.Is(err, service.ErrEmailTaken):
		http.Error(w, "Email has already been taken!", http.StatusConflict)
		return
	case errors.Is(err, sqlite3.ErrConstraintUnique): // two signups at the same moment
		http.Error(w, "Username or email has already been taken", http.StatusConflict)
		return
	case err != nil:
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	token, err := h.token.Generate(id)
	if err != nil {
		http.Error(w, "Failed to create token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, h.token.SessionCookie(token))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(ResponseFileds{Id: &id}); err != nil {
		log.Printf("encode register response: %v", err)
	}
}

// Login handles POST /login. It expects email and password, and on success
// answers 200 and sets the SessionID cookie. Wrong credentials get 401.
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	user := &AcceptableFields{}
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if user.Email == nil || user.Password == nil {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	userID, err := h.services.Login(r.Context(), *user.Email, *user.Password)
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	case err != nil:
		http.Error(w, "Failed to login", http.StatusInternalServerError)
		return
	}

	token, err := h.token.Generate(userID)
	if err != nil {
		http.Error(w, "Failed to create token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, h.token.SessionCookie(token))
	w.WriteHeader(http.StatusOK)
}

// Logout handles POST /logout by expiring the SessionID cookie. The token
// itself stays valid until it expires; it is just no longer in the browser.
func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	_, err := r.Cookie("SessionID")
	if err != nil {
		http.Error(w, "SessionID not exist in cookies", http.StatusUnauthorized)
		return
	}

	c := &http.Cookie{
		Name:     "SessionID",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		SameSite: http.SameSiteDefaultMode,
		Secure:   true,
		HttpOnly: true,
	}

	http.SetCookie(w, c)
	w.WriteHeader(http.StatusOK)
}

// Me handles GET /me, behind Middleware: it answers 200 with the logged-in
// user's profile.
func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	u, err := h.services.Me(r.Context(), uuid)
	if err != nil {
		http.Error(w, "Couldnt find user", http.StatusInternalServerError)
		return
	}

	avatar := avatarURL(h.publicURL, u.AvatarURL)
	user := &ResponseMe{&uuid, &u.Username, &u.Email, &avatar, &u.Bio, (*string)(&u.Role)}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
}
