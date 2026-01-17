package storage

import (
	"context"
	"fmt"
	"strings"
)

type Config struct {
	Provider        string
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	PublicBaseURL   string
}

func NewImageStore(ctx context.Context, cfg Config) (ImageStore, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	switch provider {
	case "", "noop":
		return NewNoopStore(), nil
	case "s3", "r2":
		return NewS3Store(ctx, cfg.Endpoint, cfg.Region, cfg.Bucket, cfg.AccessKeyID, cfg.SecretAccessKey, cfg.PublicBaseURL)
	default:
		return nil, fmt.Errorf("unsupported object store provider: %s", provider)
	}
}
