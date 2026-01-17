package storage

import "context"

type ImageStore interface {
	UploadFromURL(ctx context.Context, sourceURL string, keyPrefix string) (string, error)
}
