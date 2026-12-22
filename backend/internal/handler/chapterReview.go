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

// ChapterReviewHandler serves sending chapters to review (authors) and
// deciding on them (moderators).
type ChapterReviewHandler struct {
	services *service.ChapterReviewService
}

func NewChapterReviewHandler(review *service.ChapterReviewService) *ChapterReviewHandler {
	return &ChapterReviewHandler{review}
}

type reviewIDResponse struct {
	Id int64 `json:"id"`
}

type decideReviewFields struct {
	Status  model.ReviewStatus `json:"status"`
	Comment string             `json:"comment"`
}

type editCommentFields struct {
	Comment string `json:"comment"`
}

type reviewItem struct {
	Id         int64              `json:"id"`
	ChapterId  string             `json:"chapter_id"`
	Status     model.ReviewStatus `json:"status"`
	Contents   string             `json:"contents"`
	Comment    string             `json:"comment"`
	ReviewerId *string            `json:"reviewer_id"`
	CreatedAt  time.Time          `json:"created_at"`
}

// writeReviewError answers with the status that fits a ChapterReviewService
// error, or a 500 with fallback for anything unexpected.
func writeReviewError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrNovelNotExist),
		errors.Is(err, service.ErrChapterNotExist),
		errors.Is(err, service.ErrReviewNotExist),
		errors.Is(err, service.ErrReviewNotPending),
		errors.Is(err, service.ErrReviewNotDecided):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrDontHavePermission):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, service.ErrChapterNotDraft):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrBadReviewDecision),
		errors.Is(err, service.ErrBadReviewStatus):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

// reviewIDFromPath reads {id} from the URL. It writes a 400 and returns
// false if it is not a number.
func reviewIDFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid review ID!", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

// Submit handles POST /novel/{id}/chapter/{episode}/review, sending a draft
// chapter to review. Only the novel's author may do this.
func (h *ChapterReviewHandler) Submit(w http.ResponseWriter, r *http.Request) {
	episode, ok := episodeFromPath(w, r)
	if !ok {
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	id, err := h.services.Submit(r.Context(), uuid, r.PathValue("id"), episode)
	if err != nil {
		writeReviewError(w, err, "Failed to submit chapter!")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(reviewIDResponse{id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// GetByStatus handles GET /review?status=pending, listing reviews oldest
// first. Without ?status it lists the pending ones. For moderators.
func (h *ChapterReviewHandler) GetByStatus(w http.ResponseWriter, r *http.Request) {
	status := model.ReviewStatus(r.URL.Query().Get("status"))
	reviews, err := h.services.GetByStatus(r.Context(), status)
	if err != nil {
		writeReviewError(w, err, "Failed to get reviews!")
		return
	}

	items := make([]reviewItem, 0, len(reviews))
	for _, rv := range reviews {
		items = append(items, reviewItem{
			Id:         rv.ID,
			ChapterId:  rv.ChapterID,
			Status:     rv.Status,
			Contents:   rv.Contents,
			Comment:    rv.Comment,
			ReviewerId: rv.ReviewerID,
			CreatedAt:  rv.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Decide handles PATCH /review/{id} with {"status": "approved" or
// "rejected", "comment": "..."}. For moderators.
func (h *ChapterReviewHandler) Decide(w http.ResponseWriter, r *http.Request) {
	id, ok := reviewIDFromPath(w, r)
	if !ok {
		return
	}

	fields := decideReviewFields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	if err := h.services.Decide(r.Context(), uuid, id, fields.Status, fields.Comment); err != nil {
		writeReviewError(w, err, "Failed to decide review!")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reviewIDResponse{id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// EditComment handles PATCH /review/{id}/comment with {"comment": "..."},
// changing the comment on a decided review. The moderator making the edit
// becomes the review's reviewer. For moderators.
func (h *ChapterReviewHandler) EditComment(w http.ResponseWriter, r *http.Request) {
	id, ok := reviewIDFromPath(w, r)
	if !ok {
		return
	}

	fields := editCommentFields{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	uuid, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Please login!", http.StatusUnauthorized)
		return
	}

	if err := h.services.EditComment(r.Context(), id, uuid, fields.Comment); err != nil {
		writeReviewError(w, err, "Failed to edit review comment!")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reviewIDResponse{id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Delete handles DELETE /review/{id}. For moderators.
func (h *ChapterReviewHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := reviewIDFromPath(w, r)
	if !ok {
		return
	}

	if err := h.services.Delete(r.Context(), id); err != nil {
		writeReviewError(w, err, "Failed to delete review!")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reviewIDResponse{id}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
