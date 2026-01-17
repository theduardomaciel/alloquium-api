package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/theduardomaciel/alloquium/internal/domain"
)

type reviewRequest struct {
	MediaID string  `json:"mediaId"`
	Rating  float64 `json:"rating"`
	Comment string  `json:"comment"`
	Rank    *int    `json:"rank"`
}

func (h *Handlers) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var payload reviewRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	if payload.Rating < float64(ratingScaleMin) || payload.Rating > float64(ratingScaleMax) {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "rating out of bounds"})
		return
	}
	review := domain.UserReview{
		UserID:  userID,
		MediaID: payload.MediaID,
		Rating:  payload.Rating,
		Comment: payload.Comment,
		Rank:    payload.Rank,
		Likes:   0,
	}
	created, err := h.ReviewService.Create(r.Context(), review)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}
