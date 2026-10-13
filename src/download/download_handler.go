package download

import (
	"context"
)

type DownloadHandler interface {
	ID() string
	Name() string
	ProcessDownload(ctx context.Context) bool // Search, Lookup, Artwork, ...
	FindCandidates(ctx context.Context, query string) ([]SearchCandidate, error)
}

type SearchCandidate struct {
	DownloadKey string
	Name        string
}
