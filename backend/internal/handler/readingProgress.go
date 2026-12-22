package handler

import (
	"encoding/json"
	"errors"
	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/service"
	"net/http"
	"time"
)

// ReadingProgressHandler serves the logged-in user's reading progress.
type ReadingProgressHandler struct {
	services *service.ReadingProgressService
}

func NewReadingProgressHandler(progress *service.ReadingProgressService) *ReadingProgressHandler {
	return &ReadingProgressHandler{progress}
}

type saveProgressFields struct {
	Episode int `json:"episode"`
}

type progressItem struct {
	NovelId   string    `json:"novel_id"`
	ChapterId string    `json:"chapter_id"`
	UpdatedAt time.Time `json:"updated_at"`
}

type progressKeyResponse struct {
	NovelId string `json:"novel_id"`
}

// Save handles PUT /novel/{id}/progress with {"episode": 3}, recording that
// the logged-in user has read up to that episode.
func (h *ReadingProgressHandler) Save(w http.ResponseWriter, r *http.Request) {
	fields := saveProgressFields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	novelID := r.PathValue("id")
	err := h.services.Save(r.Context(), uuid, novelID, fields.Episode)
	switch {
	case errors.Is(err, service.ErrChapterNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case err != nil:
		http.Error(w, "Failed to save reading progress!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(progressKeyResponse{novelID}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// GetMine handles GET /me/progress, listing the logged-in user's progress
// in every novel they have started.
func (h *ReadingProgressHandler) GetMine(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	progress, err := h.services.GetByUser(r.Context(), uuid)
	if err != nil {
		http.Error(w, "Failed to get reading progress!", http.StatusInternalServerError)
		return
	}

	items := make([]progressItem, 0, len(progress))
	for _, p := range progress {
		items = append(items, progressItem{
			NovelId:   p.NovelID,
			ChapterId: p.ChapterID,
			UpdatedAt: p.UpdatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Delete handles DELETE /novel/{id}/progress, forgetting the logged-in
// user's progress in that novel.
func (h *ReadingProgressHandler) Delete(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	novelID := r.PathValue("id")
	err := h.services.Delete(r.Context(), uuid, novelID)
	switch {
	case errors.Is(err, service.ErrProgressNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case err != nil:
		http.Error(w, "Failed to delete reading progress!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(progressKeyResponse{novelID}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
