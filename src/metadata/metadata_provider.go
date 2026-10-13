package metadata

import (
	"context"

	"github.com/DaeMon87/ntz/src/download"
)

type Provider interface {
	ID() string
	Name() string
	Supports(op Operation) bool // Search, Lookup, Artwork, ...
	Search(ctx context.Context) ([]download.SearchCandidate, error)
	Lookup(ctx context.Context) (*download.SearchCandidate, error)
}
