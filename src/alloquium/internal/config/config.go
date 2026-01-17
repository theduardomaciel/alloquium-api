package config

import (
	"os"
	"time"
)

type Config struct {
	Env                      string
	HTTPAddr                 string
	DatabaseURL              string
	JWTSecret                string
	JWTIssuer                string
	JWTAccessTTL             time.Duration
	RefreshTokenTTL          time.Duration
	RefreshGraceWindow       time.Duration
	OAuthGoogleClientID      string
	OAuthGoogleClientSecret  string
	OAuthGithubClientID      string
	OAuthGithubClientSecret  string
	OAuthRedirectBaseURL     string
	CacheProvider            string
	CacheURL                 string
	ObjectStoreProvider      string
	ObjectStoreEndpoint      string
	ObjectStoreRegion        string
	ObjectStoreBucket        string
	ObjectStoreAccessKeyID   string
	ObjectStoreSecretKey     string
	ObjectStorePublicBaseURL string
	TMDBApiKey               string
	IGDBClientID             string
	IGDBClientSecret         string
}

func Load() Config {
	return Config{
		Env:                      getEnv("APP_ENV", "development"),
		HTTPAddr:                 getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:              getEnv("DATABASE_URL", ""),
		JWTSecret:                getEnv("JWT_SECRET", "change-me"),
		JWTIssuer:                getEnv("JWT_ISSUER", "alloquium"),
		JWTAccessTTL:             getDuration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTokenTTL:          getDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		RefreshGraceWindow:       getDuration("REFRESH_GRACE_WINDOW", 20*time.Second),
		OAuthGoogleClientID:      getEnv("OAUTH_GOOGLE_CLIENT_ID", ""),
		OAuthGoogleClientSecret:  getEnv("OAUTH_GOOGLE_CLIENT_SECRET", ""),
		OAuthGithubClientID:      getEnv("OAUTH_GITHUB_CLIENT_ID", ""),
		OAuthGithubClientSecret:  getEnv("OAUTH_GITHUB_CLIENT_SECRET", ""),
		OAuthRedirectBaseURL:     getEnv("OAUTH_REDIRECT_BASE_URL", "http://localhost:8080"),
		CacheProvider:            getEnv("CACHE_PROVIDER", "memory"),
		CacheURL:                 getEnv("CACHE_URL", getEnv("REDIS_URL", "")),
		ObjectStoreProvider:      getEnv("OBJECT_STORE_PROVIDER", "noop"),
		ObjectStoreEndpoint:      getEnv("OBJECT_STORE_ENDPOINT", getEnv("S3_ENDPOINT", "")),
		ObjectStoreRegion:        getEnv("OBJECT_STORE_REGION", getEnv("S3_REGION", "auto")),
		ObjectStoreBucket:        getEnv("OBJECT_STORE_BUCKET", getEnv("S3_BUCKET", "")),
		ObjectStoreAccessKeyID:   getEnv("OBJECT_STORE_ACCESS_KEY_ID", getEnv("S3_ACCESS_KEY_ID", "")),
		ObjectStoreSecretKey:     getEnv("OBJECT_STORE_SECRET_KEY", getEnv("S3_SECRET_ACCESS_KEY", "")),
		ObjectStorePublicBaseURL: getEnv("OBJECT_STORE_PUBLIC_BASE_URL", getEnv("S3_PUBLIC_BASE_URL", "")),
		TMDBApiKey:               getEnv("TMDB_API_KEY", ""),
		IGDBClientID:             getEnv("IGDB_CLIENT_ID", ""),
		IGDBClientSecret:         getEnv("IGDB_CLIENT_SECRET", ""),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return fallback
}
