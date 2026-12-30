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

type NovelHandler struct {
	services  *service.NovelService
	token     *auth.TokenManager
	publicURL string
}

type InsertNovelFields struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	CoverURL    *string `json:"cover_url"`
}

// EditableNovelFields is the body of an edit request. Every field is a
// pointer so a field left out of the JSON is left unchanged.
type EditableNovelFields struct {
	Title        *string    `json:"title"`
	Description  *string    `json:"description"`
	CoverURL     *string    `json:"cover_url"`
	ReviewStatus *string    `json:"review_status"`
	Hidden       *bool      `json:"hidden"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

// toChanges returns the fields that were sent, keyed by Novel field name, in
// the form NovelRepository.Edit expects.
func (f EditableNovelFields) toChanges() map[string]any {
	changes := map[string]any{}
	if f.Title != nil {
		changes["Title"] = *f.Title
	}
	if f.Description != nil {
		changes["Description"] = *f.Description
	}
	if f.CoverURL != nil {
		changes["CoverURL"] = *f.CoverURL
	}
	if f.ReviewStatus != nil {
		changes["ReviewStatus"] = *f.ReviewStatus
	}
	if f.Hidden != nil {
		changes["Hidden"] = *f.Hidden
	}
	if f.DeletedAt != nil {
		changes["DeletedAt"] = *f.DeletedAt
	}
	return changes
}

type novelResponse struct {
	Id string `json:"id"`
}

func NewNovelHandler(novel *service.NovelService, token *auth.TokenManager, publicURL string) *NovelHandler {
	return &NovelHandler{novel, token, publicURL}
}

func (n *NovelHandler) Delete(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	id, err := n.services.Delete(r.Context(), uuid, r.PathValue("id"))
	switch {
	case errors.Is(err, service.ErrNovelNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, service.ErrDontHavePermission):
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	case err != nil:
		http.Error(w, "Failed to delete novel!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(novelResponse{*id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (n *NovelHandler) Edit(w http.ResponseWriter, r *http.Request) {
	editableNovelFields := EditableNovelFields{}
	if err := json.NewDecoder(r.Body).Decode(&editableNovelFields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	changes := editableNovelFields.toChanges()
	if len(changes) == 0 {
		http.Error(w, "Nothing to change!", http.StatusBadRequest)
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	id, err := n.services.Edit(r.Context(), uuid, r.PathValue("id"), changes)
	switch {
	case errors.Is(err, service.ErrDuplicateTitle):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case errors.Is(err, service.ErrNovelNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, service.ErrDontHavePermission):
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	case err != nil:
		http.Error(w, "Failed to edit novel!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(novelResponse{*id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (n *NovelHandler) Insert(w http.ResponseWriter, r *http.Request) {
	var novelField = InsertNovelFields{}
	if err := json.NewDecoder(r.Body).Decode(&novelField); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	id, err := n.services.Insert(r.Context(), uuid, novelField.Title, novelField.Description, novelField.CoverURL)
	switch {
	case errors.Is(err, service.ErrDuplicateTitle):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case err != nil:
		http.Error(w, "Failed to create novel!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	novelId := novelResponse{*id}
	if err := json.NewEncoder(w).Encode(novelId); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
}

type novelSearchItem struct {
	Id          string    `json:"id"`
	AuthorId    string    `json:"author_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CoverURL    string    `json:"cover_url"`
	CreatedAt   time.Time `json:"created_at"`
}

func (n *NovelHandler) newNovelSearchItem(novel model.Novel) novelSearchItem {
	return novelSearchItem{
		Id:          novel.ID,
		AuthorId:    novel.AuthorID,
		Title:       novel.Title,
		Description: novel.Description,
		CoverURL:    coverURL(n.publicURL, novel.CoverURL),
		CreatedAt:   novel.CreatedAt,
	}
}

// GetByTitle handles GET /novel/search?title=..., listing the novels whose
// title contains the given text.
func (n *NovelHandler) GetByTitle(w http.ResponseWriter, r *http.Request) {
	novels, err := n.services.GetByTitle(r.Context(), r.URL.Query().Get("title"))
	switch {
	case errors.Is(err, service.ErrEmptySearch):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "Failed to search novels!", http.StatusInternalServerError)
		return
	}

	n.writeNovelList(w, novels)
}

// GetByTag handles GET /novel/by-tag?tag=1&tag=2, listing the novels that
// have every given tag.
func (n *NovelHandler) GetByTag(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()["tag"]
	tagIDs := make([]int64, 0, len(values))
	for _, v := range values {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			http.Error(w, "Invalid tag ID!", http.StatusBadRequest)
			return
		}
		tagIDs = append(tagIDs, id)
	}

	novels, err := n.services.GetByTag(r.Context(), tagIDs)
	switch {
	case errors.Is(err, service.ErrNoTags):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "Failed to search novels!", http.StatusInternalServerError)
		return
	}

	n.writeNovelList(w, novels)
}

// myNovelItem is a novel as its own author sees it: the public fields plus
// the status and details shown on the author page.
type myNovelItem struct {
	novelSearchItem
	Status  string   `json:"status"`
	Details []string `json:"details"`
}

// novelStatusLabel returns the label the author page shows for status.
// The labels must match NovelStatus in author-novel-row.tsx.
func novelStatusLabel(status model.ReviewStatus) string {
	switch status {
	case model.ReviewApproved:
		return "Published"
	case model.ReviewRejected:
		return "Changes needed"
	default:
		return "Pending"
	}
}

// novelDetails returns the short facts shown under a novel's title.
func novelDetails(novel model.Novel) []string {
	details := []string{"Updated " + novel.UpdatedAt.Format("2 Jan 2006")}
	if novel.Hidden {
		details = append(details, "Hidden")
	}
	return details
}

// GetByUUID handles GET /me/novel, behind Middleware: it lists the logged-in
// user's own novels.
func (n *NovelHandler) GetByUUID(w http.ResponseWriter, r *http.Request) {
	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	novels, err := n.services.GetByUUID(r.Context(), uuid)
	if err != nil {
		http.Error(w, "Failed to get novels!", http.StatusInternalServerError)
		return
	}

	items := make([]myNovelItem, 0, len(novels))
	for _, novel := range novels {
		items = append(items, myNovelItem{
			novelSearchItem: n.newNovelSearchItem(novel),
			Status:          novelStatusLabel(novel.ReviewStatus),
			Details:         novelDetails(novel),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// writeNovelList writes novels as a JSON list of novelSearchItem.
func (n *NovelHandler) writeNovelList(w http.ResponseWriter, novels []model.Novel) {
	items := make([]novelSearchItem, 0, len(novels))
	for _, novel := range novels {
		items = append(items, n.newNovelSearchItem(novel))
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
