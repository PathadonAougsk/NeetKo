package handler

import (
	"encoding/json"
	"errors"
	"neetneko/backend/internal/auth"
	"neetneko/backend/internal/service"
	"net/http"
	"strconv"
)

type TagHandler struct {
	services *service.TagService
	token    *auth.TokenManager
}

type editableTagFields struct {
	Title *string `json:"title"`
	Nsfw  *bool   `json:"nsfw"`
}

// toChanges returns the fields that were sent, keyed by Tag field name, in
// the form TagRepository.Update expects.
func (f editableTagFields) toChanges() map[string]any {
	changes := map[string]any{}
	if f.Title != nil {
		changes["Title"] = *f.Title
	}
	if f.Nsfw != nil {
		changes["NSFW"] = *f.Nsfw
	}
	return changes
}

type insertFields struct {
	Title string `json:"title"`
	Nsfw  bool   `json:"nsfw"`
}

type responseFields struct {
	Id string `json:"id"`
}

func NewTagHandler(tag *service.TagService, token *auth.TokenManager) *TagHandler {
	return &TagHandler{tag, token}
}

// Edit handles PATCH /tag/{id}, changing the title and/or NSFW flag that the
// JSON body sends.
func (h *TagHandler) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid tag ID!", http.StatusBadRequest)
		return
	}

	fields := editableTagFields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	changes := fields.toChanges()
	if len(changes) == 0 {
		http.Error(w, "Nothing to change!", http.StatusBadRequest)
		return
	}

	err = h.services.Edit(r.Context(), id, changes)
	switch {
	case errors.Is(err, service.ErrTagNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, service.ErrDuplicateTag):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case err != nil:
		http.Error(w, "Couldnt edit this tag!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(responseFields{strconv.FormatInt(id, 10)}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *TagHandler) Insert(w http.ResponseWriter, r *http.Request) {
	tag := insertFields{}
	if err := json.NewDecoder(r.Body).Decode(&tag); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	id, err := h.services.Insert(r.Context(), tag.Title, tag.Nsfw)
	switch {
	case errors.Is(err, service.ErrDuplicateTag):
		http.Error(w, "This tag already exist!", http.StatusConflict)
		return
	case err != nil:
		http.Error(w, "Couldnt create this tag!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(responseFields{*id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

type tagItem struct {
	Id    string `json:"id"`
	Title string `json:"title"`
	Nsfw  bool   `json:"nsfw"`
}

// GetAll handles GET /tag, listing every tag.
func (h *TagHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	tags, err := h.services.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Couldnt get tags!", http.StatusInternalServerError)
		return
	}

	items := make([]tagItem, 0, len(tags))
	for _, tag := range tags {
		items = append(items, tagItem{
			Id:    strconv.FormatInt(tag.ID, 10),
			Title: tag.Title,
			Nsfw:  tag.NSFW,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Delete handles DELETE /tag/{id}. Novels that had the tag lose it too.
func (h *TagHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid tag ID!", http.StatusBadRequest)
		return
	}

	err = h.services.Delete(r.Context(), id)
	switch {
	case errors.Is(err, service.ErrTagNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case err != nil:
		http.Error(w, "Couldnt delete this tag!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(responseFields{strconv.FormatInt(id, 10)}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
