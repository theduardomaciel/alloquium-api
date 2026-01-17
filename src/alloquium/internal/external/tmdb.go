package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/theduardomaciel/alloquium/internal/domain"
)

type TMDBClient struct {
	apiKey       string
	httpClient   *http.Client
	imageBase    string
	posterSize   string
	backdropSize string
}

func NewTMDBClient(apiKey string) *TMDBClient {
	return &TMDBClient{
		apiKey:       apiKey,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
		imageBase:    "https://image.tmdb.org/t/p",
		posterSize:   "w500",
		backdropSize: "w1280",
	}
}

func (c *TMDBClient) Source() domain.MediaSource {
	return domain.SourceTMDB
}

func (c *TMDBClient) Supports(mediaType domain.MediaType) bool {
	switch mediaType {
	case domain.MediaTypeMovie, domain.MediaTypeSeries:
		return true
	default:
		return false
	}
}

func (c *TMDBClient) Search(ctx context.Context, query string, mediaType domain.MediaType) ([]domain.MediaSearchResult, error) {
	if c.apiKey == "" {
		return nil, nil
	}
	endpoint := "https://api.themoviedb.org/3/search/multi"
	if mediaType == domain.MediaTypeMovie {
		endpoint = "https://api.themoviedb.org/3/search/movie"
	}
	if mediaType == domain.MediaTypeSeries {
		endpoint = "https://api.themoviedb.org/3/search/tv"
	}

	params := url.Values{}
	params.Set("api_key", c.apiKey)
	params.Set("query", query)
	params.Set("include_adult", "false")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("tmdb search failed: %s", resp.Status)
	}

	var payload struct {
		Results []struct {
			ID            int    `json:"id"`
			MediaType     string `json:"media_type"`
			Title         string `json:"title"`
			Name          string `json:"name"`
			Overview      string `json:"overview"`
			ReleaseDate   string `json:"release_date"`
			FirstAirDate  string `json:"first_air_date"`
			PosterPath    string `json:"poster_path"`
			BackdropPath  string `json:"backdrop_path"`
			OriginalName  string `json:"original_name"`
			OriginalTitle string `json:"original_title"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	results := make([]domain.MediaSearchResult, 0, len(payload.Results))
	for _, item := range payload.Results {
		mappedType := mediaType
		if mediaType == "" {
			mappedType = mapTMDBType(item.MediaType)
		}
		if mappedType != domain.MediaTypeMovie && mappedType != domain.MediaTypeSeries {
			continue
		}
		title := item.Title
		if title == "" {
			title = item.Name
		}
		originalTitle := item.OriginalTitle
		if originalTitle == "" {
			originalTitle = item.OriginalName
		}
		releaseDate := parseDate(item.ReleaseDate)
		if releaseDate == nil {
			releaseDate = parseDate(item.FirstAirDate)
		}
		media := domain.Media{
			Type:          mappedType,
			Title:         title,
			OriginalTitle: originalTitle,
			Description:   item.Overview,
			ReleaseDate:   releaseDate,
		}
		images := make([]domain.MediaImage, 0, 2)
		if item.PosterPath != "" {
			images = append(images, domain.MediaImage{
				Type:      domain.ImagePoster,
				SourceURL: c.buildImageURL(c.posterSize, item.PosterPath),
			})
		}
		if item.BackdropPath != "" {
			images = append(images, domain.MediaImage{
				Type:      domain.ImageBackdrop,
				SourceURL: c.buildImageURL(c.backdropSize, item.BackdropPath),
			})
		}
		results = append(results, domain.MediaSearchResult{
			ExternalSource: domain.SourceTMDB,
			ExternalID:     fmt.Sprintf("%d", item.ID),
			Media:          media,
			Images:         images,
			CriticReviews:  nil,
			UserReviews:    nil,
		})
	}
	return results, nil
}

func (c *TMDBClient) buildImageURL(size string, path string) string {
	return fmt.Sprintf("%s/%s/%s", strings.TrimSuffix(c.imageBase, "/"), size, strings.TrimPrefix(path, "/"))
}

func mapTMDBType(mediaType string) domain.MediaType {
	switch mediaType {
	case "movie":
		return domain.MediaTypeMovie
	case "tv":
		return domain.MediaTypeSeries
	default:
		return ""
	}
}

func parseDate(value string) *time.Time {
	if value == "" {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil
	}
	return &parsed
}
