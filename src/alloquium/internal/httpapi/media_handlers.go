package httpapi

import (
	"net/http"
	"time"

	"github.com/theduardomaciel/alloquium/internal/domain"
)

type ratingResponse struct {
	Average  float64 `json:"average"`
	Count    int     `json:"count"`
	ScaleMin int     `json:"scaleMin"`
	ScaleMax int     `json:"scaleMax"`
}

type mediaResponse struct {
	ID            string                     `json:"id"`
	Title         string                     `json:"title"`
	TitleURL      string                     `json:"titleUrl,omitempty"`
	Description   string                     `json:"description"`
	Rating        ratingResponse             `json:"rating"`
	ThumbnailURL  string                     `json:"thumbnailUrl,omitempty"`
	BackgroundURL string                     `json:"backgroundUrl,omitempty"`
	PosterURL     string                     `json:"posterUrl,omitempty"`
	Genres        []string                   `json:"genres"`
	ReleasedAt    string                     `json:"releasedAt,omitempty"`
	Producers     []domain.Producer          `json:"producers"`
	Distributors  []domain.Producer          `json:"distributors,omitempty"`
	Countries     []string                   `json:"countries"`
	Platforms     []domain.StreamingPlatform `json:"platforms"`
	CriticReviews []domain.CriticReview      `json:"criticReviews"`
	UserReviews   []userReviewResponse       `json:"userReviews"`
}

type userReviewResponse struct {
	ID          string   `json:"id"`
	User        userInfo `json:"user"`
	Rating      float64  `json:"rating"`
	PublishedAt string   `json:"publishedAt"`
	Comment     string   `json:"comment,omitempty"`
	Rank        *int     `json:"rank,omitempty"`
	Likes       int      `json:"likes,omitempty"`
}

type userInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	ImageURL string `json:"imageUrl,omitempty"`
}

func (h *Handlers) SearchMedia(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "missing query"})
		return
	}
	mediaType := domain.MediaType(r.URL.Query().Get("type"))
	results, err := h.MediaService.Search(r.Context(), query, mediaType)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	payload := make([]mediaResponse, 0, len(results))
	for _, result := range results {
		payload = append(payload, mapMediaResponse(result))
	}
	WriteJSON(w, http.StatusOK, map[string]interface{}{"results": payload})
}

func (h *Handlers) GetMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	result, err := h.MediaService.GetByID(r.Context(), id)
	if err != nil {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	WriteJSON(w, http.StatusOK, mapMediaResponse(result))
}

func mapMediaResponse(result domain.MediaSearchResult) mediaResponse {
	poster := pickImage(result.Images, domain.ImagePoster)
	backdrop := pickImage(result.Images, domain.ImageBackdrop)
	thumbnail := pickImage(result.Images, domain.ImageThumbnail)
	userReviews := make([]userReviewResponse, 0, len(result.UserReviews))
	for _, review := range result.UserReviews {
		userReviews = append(userReviews, userReviewResponse{
			ID:          review.ID,
			User:        userInfo{ID: review.UserID},
			Rating:      review.Rating,
			PublishedAt: review.PublishedAt.Format(time.RFC3339),
			Comment:     review.Comment,
			Rank:        review.Rank,
			Likes:       review.Likes,
		})
	}
	released := ""
	if result.Media.ReleaseDate != nil {
		released = result.Media.ReleaseDate.Format("2006-01-02")
	}
	return mediaResponse{
		ID:            result.Media.ID,
		Title:         result.Media.Title,
		Description:   result.Media.Description,
		Rating:        ratingResponse{Average: result.AverageUserScore, Count: len(result.UserReviews), ScaleMin: ratingScaleMin, ScaleMax: ratingScaleMax},
		ThumbnailURL:  thumbnail,
		BackgroundURL: backdrop,
		PosterURL:     poster,
		Genres:        result.Genres,
		ReleasedAt:    released,
		Producers:     result.Producers,
		Distributors:  result.Distributors,
		Countries:     result.Countries,
		Platforms:     result.Platforms,
		CriticReviews: result.CriticReviews,
		UserReviews:   userReviews,
	}
}

func pickImage(images []domain.MediaImage, imageType domain.ImageType) string {
	for _, image := range images {
		if image.Type == imageType {
			if image.StorageURL != "" {
				return image.StorageURL
			}
			return image.SourceURL
		}
	}
	return ""
}
