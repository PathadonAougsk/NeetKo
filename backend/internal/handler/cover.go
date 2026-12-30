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
	"strings"
	"time"
)

type CoverHandler struct {
	r2Storage *storage.R2Storage
	novels    *service.NovelService
	publicURL string
}

func NewCoverHandler(storage *storage.R2Storage, novels *service.NovelService, publicURL string) *CoverHandler {
	return &CoverHandler{r2Storage: storage, novels: novels, publicURL: publicURL}
}

func (c *CoverHandler) GeneratePresignURL(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login..", http.StatusUnauthorized)
		return
	}

	novelID := r.PathValue("id")
	if err := c.novels.CheckAuthor(r.Context(), uuid, novelID); err != nil {
		writeCoverError(w, err)
		return
	}

	writePresign(w, r, c.r2Storage, storage.CoverKey(novelID), "image/png", "image/jpeg")
}

// coverURL turns a saved cover into a full address. A novel can also be created
// or edited with a full address, which is returned as it is.
func coverURL(publicURL, cover string) string {
	if strings.HasPrefix(cover, "https://") || strings.HasPrefix(cover, "http://") {
		return cover
	}
	return avatarURL(publicURL, cover)
}

type coverResponse struct {
	CoverURL string `json:"cover_url"`
}

func writeCoverError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNovelNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrDontHavePermission):
		http.Error(w, err.Error(), http.StatusForbidden)
	default:
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		log.Print(err)
	}
}

func (c *CoverHandler) Save(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login..", http.StatusUnauthorized)
		return
	}

	novelID := r.PathValue("id")
	path := fmt.Sprintf("%s?v=%d", storage.CoverKey(novelID), time.Now().UnixMilli())

	if err := c.novels.SetCover(r.Context(), uuid, novelID, path); err != nil {
		writeCoverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(coverResponse{CoverURL: coverURL(c.publicURL, path)}); err != nil {
		log.Printf("encode cover response: %v", err)
	}
}
