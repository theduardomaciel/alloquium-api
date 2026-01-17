package external

import (
	"context"

	"github.com/theduardomaciel/alloquium/internal/domain"
)

type Connector interface {
	Source() domain.MediaSource
	Supports(mediaType domain.MediaType) bool
	Search(ctx context.Context, query string, mediaType domain.MediaType) ([]domain.MediaSearchResult, error)
}
