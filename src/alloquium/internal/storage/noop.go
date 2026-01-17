package storage

import "context"

type NoopStore struct{}

func NewNoopStore() *NoopStore {
	return &NoopStore{}
}

func (n *NoopStore) UploadFromURL(_ context.Context, sourceURL string, _ string) (string, error) {
	return sourceURL, nil
}
