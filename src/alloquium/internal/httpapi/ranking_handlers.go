package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/theduardomaciel/alloquium/internal/domain"
)

type rankingRequest struct {
	MediaType string `json:"mediaType"`
	Items     []struct {
		MediaID  string `json:"mediaId"`
		Position int    `json:"position"`
	} `json:"items"`
}

func (h *Handlers) SetRanking(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var payload rankingRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	items := make([]domain.UserRankingItem, 0, len(payload.Items))
	for _, item := range payload.Items {
		items = append(items, domain.UserRankingItem{
			MediaID:  item.MediaID,
			Position: item.Position,
		})
	}
	ranking, err := h.RankingService.SetRanking(r.Context(), userID, domain.MediaType(payload.MediaType), items)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusOK, ranking)
}

func (h *Handlers) GetRanking(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	mediaType := domain.MediaType(r.URL.Query().Get("type"))
	_, items, err := h.RankingService.GetRanking(r.Context(), userID, mediaType)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusOK, map[string]interface{}{"items": items})
}
