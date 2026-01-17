package cache

import (
	"errors"
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	Provider string
	URL      string
}

func NewStore(cfg Config) (Store, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	switch provider {
	case "", "memory":
		return NewMemoryStore(), nil
	case "redis":
		if cfg.URL == "" {
			return nil, errors.New("cache url is required for redis provider")
		}
		redisOpts, err := redis.ParseURL(cfg.URL)
		if err != nil {
			return nil, err
		}
		return NewRedisStore(redis.NewClient(redisOpts)), nil
	default:
		return nil, fmt.Errorf("unsupported cache provider: %s", provider)
	}
}
