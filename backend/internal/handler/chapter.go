package handler

import (
	"encoding/json"
	"errors"
	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/model"
	"neetneko/backend/internal/service"
	"net/http"
	"strconv"
	"time"
)

// ChapterHandler serves the chapters of a novel under
// /novel/{id}/chapter, where {episode} picks one chapter.
type ChapterHandler struct {
	services *service.ChapterService
}

func NewChapterHandler(chapter *service.ChapterService) *ChapterHandler {
	return &ChapterHandler{chapter}
}

type insertChapterFields struct {
	Episode  int    `json:"episode"`
	Title    string `json:"title"`
	Contents string `json:"contents"`
}

// editableChapterFields is the body of an edit request. Every field is a
// pointer so a field left out of the JSON is left unchanged. State is left
// out on purpose: moving a chapter through review is not the author's call.
type editableChapterFields struct {
	Episode   *int       `json:"episode"`
	Title     *string    `json:"title"`
	Contents  *string    `json:"contents"`
	PublishAt *time.Time `json:"publish_at"`
}

// toChanges returns the fields that were sent, keyed by Chapter field name,
// in the form ChapterRepository.Edit expects.
func (f editableChapterFields) toChanges() map[string]any {
	changes := map[string]any{}
	if f.Episode != nil {
		changes["Episode"] = *f.Episode
	}
	if f.Title != nil {
		changes["Title"] = *f.Title
	}
	if f.Contents != nil {
		changes["Contents"] = *f.Contents
	}
	if f.PublishAt != nil {
		changes["PublishAt"] = *f.PublishAt
	}
	return changes
}

type chapterIDResponse struct {
	Id string `json:"id"`
}

type chapterKeyResponse struct {
	NovelId string `json:"novel_id"`
	Episode int    `json:"episode"`
}

// chapterItem is one entry of a chapter list, without the contents.
type chapterItem struct {
	NovelId   string             `json:"novel_id"`
	Episode   int                `json:"episode"`
	Title     string             `json:"title"`
	State     model.ChapterState `json:"state"`
	PublishAt *time.Time         `json:"publish_at"`
}

// chapterResponse is a whole chapter, contents included.
type chapterResponse struct {
	Id        string             `json:"id"`
	NovelId   string             `json:"novel_id"`
	Episode   int                `json:"episode"`
	Title     string             `json:"title"`
	Contents  string             `json:"contents"`
	State     model.ChapterState `json:"state"`
	PublishAt *time.Time         `json:"publish_at"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

// episodeFromPath reads {episode} from the URL. It writes a 400 and returns
// false if it is not a number.
func episodeFromPath(w http.ResponseWriter, r *http.Request) (int, bool) {
	episode, err := strconv.Atoi(r.PathValue("episode"))
	if err != nil {
		http.Error(w, "Invalid episode!", http.StatusBadRequest)
		return 0, false
	}
	return episode, true
}

// writeChapterError answers with the status that fits a ChapterService
// error, or a 500 with fallback for anything unexpected.
func writeChapterError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrNovelNotExist),
		errors.Is(err, service.ErrChapterNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrDontHavePermission):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, service.ErrDuplicateEpisode):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrInvalidEpisode),
		errors.Is(err, service.ErrEmptyChapterTitle):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

// Insert handles POST /novel/{id}/chapter, creating a draft chapter.
// Only the novel's author may do this.
func (h *ChapterHandler) Insert(w http.ResponseWriter, r *http.Request) {
	fields := insertChapterFields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	id, err := h.services.Insert(r.Context(), uuid, r.PathValue("id"), fields.Episode, fields.Title, fields.Contents)
	if err != nil {
		writeChapterError(w, err, "Failed to create chapter!")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(chapterIDResponse{*id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Edit handles PATCH /novel/{id}/chapter/{episode}, changing the fields the
// JSON body sends. Only the novel's author may do this.
func (h *ChapterHandler) Edit(w http.ResponseWriter, r *http.Request) {
	episode, ok := episodeFromPath(w, r)
	if !ok {
		return
	}

	fields := editableChapterFields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	changes := fields.toChanges()
	if len(changes) == 0 {
		http.Error(w, "Nothing to change!", http.StatusBadRequest)
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	novelID := r.PathValue("id")
	if err := h.services.Edit(r.Context(), uuid, novelID, episode, changes); err != nil {
		writeChapterError(w, err, "Failed to edit chapter!")
		return
	}

	// The episode may have changed, so answer with where the chapter is now.
	if fields.Episode != nil {
		episode = *fields.Episode
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(chapterKeyResponse{novelID, episode}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Delete handles DELETE /novel/{id}/chapter/{episode}. Only the novel's
// author may do this.
func (h *ChapterHandler) Delete(w http.ResponseWriter, r *http.Request) {
	episode, ok := episodeFromPath(w, r)
	if !ok {
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	novelID := r.PathValue("id")
	if err := h.services.Delete(r.Context(), uuid, novelID, episode); err != nil {
		writeChapterError(w, err, "Failed to delete chapter!")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(chapterKeyResponse{novelID, episode}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// GetAll handles GET /novel/{id}/chapter, listing the novel's chapters by
// episode, without their contents.
func (h *ChapterHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	chapters, err := h.services.GetAll(r.Context(), r.PathValue("id"))
	if err != nil {
		writeChapterError(w, err, "Failed to get chapters!")
		return
	}

	items := make([]chapterItem, 0, len(chapters))
	for _, c := range chapters {
		items = append(items, chapterItem{
			NovelId:   c.NovelID,
			Episode:   c.Episode,
			Title:     c.Title,
			State:     c.State,
			PublishAt: c.PublishAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Get handles GET /novel/{id}/chapter/{episode}, answering with the whole
// chapter, contents included.
func (h *ChapterHandler) Get(w http.ResponseWriter, r *http.Request) {
	episode, ok := episodeFromPath(w, r)
	if !ok {
		return
	}

	c, err := h.services.Get(r.Context(), r.PathValue("id"), episode)
	if err != nil {
		writeChapterError(w, err, "Failed to get chapter!")
		return
	}

	resp := chapterResponse{
		Id:        c.ID,
		NovelId:   c.NovelID,
		Episode:   c.Episode,
		Title:     c.Title,
		Contents:  c.Contents,
		State:     c.State,
		PublishAt: c.PublishAt,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
