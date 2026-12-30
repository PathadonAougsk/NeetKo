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
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CoverURL    *string  `json:"cover_url"`
	TagIDs      []string `json:"tag_ids"`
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
	TagIDs       *[]string  `json:"tag_ids"` // replaces all of the novel's tags
}

// parseTagIDs converts tag IDs from JSON, where they are text, to numbers.
func parseTagIDs(values []string) ([]int64, error) {
	ids := make([]int64, 0, len(values))
	for _, v := range values {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// toChanges returns the fields that were sent, keyed by Novel field name, in
// the form NovelRepository.Edit expects. TagIDs is left to Edit, because its IDs
// can be invalid.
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
	if editableNovelFields.TagIDs != nil {
		tagIDs, err := parseTagIDs(*editableNovelFields.TagIDs)
		if err != nil {
			http.Error(w, "Invalid tag ID!", http.StatusBadRequest)
			return
		}
		changes["TagIDs"] = tagIDs
	}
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
	case errors.Is(err, service.ErrBadNovelStatus), errors.Is(err, service.ErrTagNotExist):
		http.Error(w, err.Error(), http.StatusBadRequest)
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

// Restore handles PATCH /novel/restore/{id}, cancelling the novel's deletion.
// Restoring a novel that is not marked for deletion also succeeds.
func (n *NovelHandler) Restore(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	id, err := n.services.Restore(r.Context(), userID, r.PathValue("id"))
	switch {
	case errors.Is(err, service.ErrNovelNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, service.ErrDontHavePermission):
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	case err != nil:
		http.Error(w, "Failed to restore novel!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(novelResponse{*id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

type decideNovelFields struct {
	Status model.ReviewStatus `json:"status"`
}

// Decide handles PATCH /novel/review/{id} with {"status": "approved" or
// "rejected"}, deciding on a pending novel. For moderators.
func (n *NovelHandler) Decide(w http.ResponseWriter, r *http.Request) {
	fields := decideNovelFields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	id, err := n.services.Decide(r.Context(), r.PathValue("id"), fields.Status)
	switch {
	case errors.Is(err, service.ErrBadReviewDecision):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, service.ErrNovelNotExist):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, service.ErrNovelNotPending):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case err != nil:
		http.Error(w, "Failed to review novel!", http.StatusInternalServerError)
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

	tagIDs, err := parseTagIDs(novelField.TagIDs)
	if err != nil {
		http.Error(w, "Invalid tag ID!", http.StatusBadRequest)
		return
	}

	id, err := n.services.Insert(r.Context(), uuid, novelField.Title, novelField.Description, novelField.CoverURL, tagIDs)
	switch {
	case errors.Is(err, service.ErrTagNotExist):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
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
	tagIDs, err := parseTagIDs(r.URL.Query()["tag"])
	if err != nil {
		http.Error(w, "Invalid tag ID!", http.StatusBadRequest)
		return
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
// the status and details shown on the author page, and the tags for the edit form.
type myNovelItem struct {
	novelSearchItem
	Status    string     `json:"status"`
	Details   []string   `json:"details"`
	Tags      []tagItem  `json:"tags"`
	DeletedAt *time.Time `json:"deleted_at"` // when it will be deleted for good, or null
}

// novelStatusLabel returns the label the author page shows for novel.
// The labels must match NovelStatus in author-novel-row.tsx.
func novelStatusLabel(novel model.Novel) string {
	if novel.DeletedAt != nil {
		return "Deleted"
	}
	switch novel.ReviewStatus {
	case model.ReviewDraft:
		return "Draft"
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
// user's own novels, including the ones marked for deletion.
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

	tags, err := n.services.GetTagsByAuthor(r.Context(), uuid)
	if err != nil {
		http.Error(w, "Failed to get novels!", http.StatusInternalServerError)
		return
	}

	items := make([]myNovelItem, 0, len(novels))
	for _, novel := range novels {
		novelTags := make([]tagItem, 0, len(tags[novel.ID]))
		for _, tag := range tags[novel.ID] {
			novelTags = append(novelTags, tagItem{strconv.FormatInt(tag.ID, 10), tag.Title, tag.NSFW})
		}
		items = append(items, myNovelItem{
			novelSearchItem: n.newNovelSearchItem(novel),
			Status:          novelStatusLabel(novel),
			Details:         novelDetails(novel),
			Tags:            novelTags,
			DeletedAt:       novel.DeletedAt,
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
