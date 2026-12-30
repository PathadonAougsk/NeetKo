package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/service"
	"neetneko/backend/internal/storage"
	"net/http"
	"slices"
	"time"
)

type AvatarHandler struct {
	r2Storage *storage.R2Storage
	users     *service.UserService
	publicURL string
}

// NewAvatarHandler returns an AvatarHandler that signs uploads with storage and
// saves avatars with users. publicURL is the bucket's public address, without a
// slash at the end.
func NewAvatarHandler(storage *storage.R2Storage, users *service.UserService, publicURL string) *AvatarHandler {
	return &AvatarHandler{r2Storage: storage, users: users, publicURL: publicURL}
}

type requestfields struct {
	Size int64  `json:"size"`
	Type string `json:"type"` // image/png if left out
}

type responsefields struct {
	Url    string            `json:"url"`
	Header map[string]string `json:"headers"`
}

func (c *AvatarHandler) GeneratePresignURL(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login..", http.StatusUnauthorized)
		return
	}

	writePresign(w, r, c.r2Storage, storage.AvatarKey(uuid), "image/png")
}

// writePresign answers with a signed upload for key, if the file is one of
// types. The caller must have checked that the user may write to key.
func writePresign(w http.ResponseWriter, r *http.Request, r2 *storage.R2Storage, key string, types ...string) {
	fields := requestfields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if fields.Type == "" {
		fields.Type = "image/png"
	}
	if !slices.Contains(types, fields.Type) {
		http.Error(w, "This image type is not supported!", http.StatusBadRequest)
		return
	}

	preSign, err := r2.PresignUpload(r.Context(), key, fields.Type, fields.Size)
	switch {
	case errors.Is(err, storage.ErrAvatarSize):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	responseFields := responsefields{
		Url: preSign.URL,
		Header: map[string]string{
			"Content-Type":  preSign.SignedHeader.Get("Content-Type"),
			"Cache-Control": preSign.SignedHeader.Get("Cache-Control"),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(&responseFields); err != nil {
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		log.Print(err)
		return
	}
}

// avatarURL turns a saved avatar path into a full address. It returns "" for a
// user with no avatar, or if publicURL is not set.
func avatarURL(publicURL, path string) string {
	if publicURL == "" || path == "" {
		return ""
	}
	return publicURL + "/" + path
}

type avatarResponse struct {
	Avatar string `json:"avatar"`
}

// Save handles PUT /me/avatar, behind Middleware. The browser calls it once its
// upload to R2 has succeeded. It takes no body: the path is built from the
// user's ID, so nobody can save a link of their own. Only the path is stored, so
// the bucket's address can change. It answers 200 with the full new address.
func (c *AvatarHandler) Save(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login..", http.StatusUnauthorized)
		return
	}

	// The file always has the same key, so v makes browsers fetch the new picture
	// instead of showing the cached one.
	path := fmt.Sprintf("%s?v=%d", storage.AvatarKey(uuid), time.Now().UnixMilli())

	if err := c.users.SetAvatar(r.Context(), uuid, path); err != nil {
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(avatarResponse{Avatar: avatarURL(c.publicURL, path)}); err != nil {
		log.Printf("encode avatar response: %v", err)
	}
}
