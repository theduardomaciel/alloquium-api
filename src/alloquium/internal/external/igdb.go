package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/theduardomaciel/alloquium/internal/domain"
)

type IGDBClient struct {
	clientID     string
	clientSecret string
	httpClient   *http.Client

	mu          sync.Mutex
	accessToken string
	expiresAt   time.Time
}

func NewIGDBClient(clientID, clientSecret string) *IGDBClient {
	return &IGDBClient{
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *IGDBClient) Source() domain.MediaSource {
	return domain.SourceIGDB
}

func (c *IGDBClient) Supports(mediaType domain.MediaType) bool {
	return mediaType == domain.MediaTypeGame
}

func (c *IGDBClient) Search(ctx context.Context, query string, mediaType domain.MediaType) ([]domain.MediaSearchResult, error) {
	if c.clientID == "" || c.clientSecret == "" {
		return nil, nil
	}
	if mediaType != "" && mediaType != domain.MediaTypeGame {
		return nil, nil
	}
	token, err := c.getToken(ctx)
	if err != nil {
		return nil, err
	}
	body := fmt.Sprintf("search \"%s\"; fields name,summary,first_release_date,cover.url; limit 10;", escapeIGDBQuery(query))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.igdb.com/v4/games", strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Client-ID", c.clientID)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "text/plain")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("igdb search failed: %s", resp.Status)
	}

	var payload []struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		Summary      string `json:"summary"`
		FirstRelease int64  `json:"first_release_date"`
		Cover        *struct {
			URL string `json:"url"`
		} `json:"cover"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	results := make([]domain.MediaSearchResult, 0, len(payload))
	for _, item := range payload {
		var releaseDate *time.Time
		if item.FirstRelease > 0 {
			t := time.Unix(item.FirstRelease, 0)
			releaseDate = &t
		}
		media := domain.Media{
			Type:        domain.MediaTypeGame,
			Title:       item.Name,
			Description: item.Summary,
			ReleaseDate: releaseDate,
		}
		images := []domain.MediaImage{}
		if item.Cover != nil && item.Cover.URL != "" {
			images = append(images, domain.MediaImage{
				Type:      domain.ImagePoster,
				SourceURL: normalizeIGDBImage(item.Cover.URL),
			})
		}
		results = append(results, domain.MediaSearchResult{
			ExternalSource: domain.SourceIGDB,
			ExternalID:     fmt.Sprintf("%d", item.ID),
			Media:          media,
			Images:         images,
		})
	}
	return results, nil
}

func (c *IGDBClient) getToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.accessToken != "" && time.Now().Before(c.expiresAt) {
		token := c.accessToken
		c.mu.Unlock()
		return token, nil
	}
	c.mu.Unlock()

	payload := url.Values{}
	payload.Set("client_id", c.clientID)
	payload.Set("client_secret", c.clientSecret)
	payload.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://id.twitch.tv/oauth2/token", strings.NewReader(payload.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("igdb token failed: %s", resp.Status)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}

	c.mu.Lock()
	c.accessToken = tokenResp.AccessToken
	c.expiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn-30) * time.Second)
	c.mu.Unlock()

	return tokenResp.AccessToken, nil
}

func escapeIGDBQuery(value string) string {
	return strings.ReplaceAll(value, "\"", "")
}

func normalizeIGDBImage(value string) string {
	if strings.HasPrefix(value, "//") {
		return "https:" + value
	}
	return value
}
