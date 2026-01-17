package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type OAuthProvider string

const (
	ProviderGoogle OAuthProvider = "google"
	ProviderGithub OAuthProvider = "github"
)

type OAuthUser struct {
	ProviderUserID string
	Email          string
	Name           string
	AvatarURL      string
}

type OAuthClient struct {
	GoogleConfig *oauth2.Config
	GithubConfig *oauth2.Config
	HTTPClient   *http.Client
}

func NewOAuthClient(googleClientID, googleClientSecret, githubClientID, githubClientSecret, redirectBaseURL string) *OAuthClient {
	return &OAuthClient{
		GoogleConfig: &oauth2.Config{
			ClientID:     googleClientID,
			ClientSecret: googleClientSecret,
			RedirectURL:  redirectBaseURL + "/auth/oauth/google/callback",
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		},
		GithubConfig: &oauth2.Config{
			ClientID:     githubClientID,
			ClientSecret: githubClientSecret,
			RedirectURL:  redirectBaseURL + "/auth/oauth/github/callback",
			Scopes:       []string{"read:user", "user:email"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://github.com/login/oauth/authorize",
				TokenURL: "https://github.com/login/oauth/access_token",
			},
		},
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *OAuthClient) AuthCodeURL(provider OAuthProvider, state string) (string, error) {
	switch provider {
	case ProviderGoogle:
		return c.GoogleConfig.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
	case ProviderGithub:
		return c.GithubConfig.AuthCodeURL(state, oauth2.AccessTypeOnline), nil
	default:
		return "", errors.New("unsupported provider")
	}
}

func (c *OAuthClient) Exchange(ctx context.Context, provider OAuthProvider, code string) (*oauth2.Token, error) {
	switch provider {
	case ProviderGoogle:
		return c.GoogleConfig.Exchange(ctx, code)
	case ProviderGithub:
		return c.GithubConfig.Exchange(ctx, code)
	default:
		return nil, errors.New("unsupported provider")
	}
}

func (c *OAuthClient) FetchUser(ctx context.Context, provider OAuthProvider, token *oauth2.Token) (*OAuthUser, error) {
	switch provider {
	case ProviderGoogle:
		return c.fetchGoogleUser(ctx, token)
	case ProviderGithub:
		return c.fetchGithubUser(ctx, token)
	default:
		return nil, errors.New("unsupported provider")
	}
}

func (c *OAuthClient) fetchGoogleUser(ctx context.Context, token *oauth2.Token) (*OAuthUser, error) {
	client := c.GoogleConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v3/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var payload struct {
		Sub     string `json:"sub"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return &OAuthUser{
		ProviderUserID: payload.Sub,
		Email:          payload.Email,
		Name:           payload.Name,
		AvatarURL:      payload.Picture,
	}, nil
}

func (c *OAuthClient) fetchGithubUser(ctx context.Context, token *oauth2.Token) (*OAuthUser, error) {
	client := c.GithubConfig.Client(ctx, token)
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var payload struct {
		ID        int    `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	primaryEmail, _ := fetchGithubEmail(client)
	return &OAuthUser{
		ProviderUserID: strconv.Itoa(payload.ID),
		Email:          primaryEmail,
		Name:           payload.Name,
		AvatarURL:      payload.AvatarURL,
	}, nil
}

func fetchGithubEmail(client *http.Client) (string, error) {
	resp, err := client.Get("https://api.github.com/user/emails")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}
	for _, email := range emails {
		if email.Primary && email.Verified {
			return email.Email, nil
		}
	}
	if len(emails) > 0 {
		return emails[0].Email, nil
	}
	return "", nil
}
