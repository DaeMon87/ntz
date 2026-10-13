package metadata

import (
	"context"
	"slices"

	"github.com/DaeMon87/ntz/src/download"
)

var OpList = []Operation{OperationSongData, OperationArtistData, OperationAlbumData}

type MusicbrainzProvider struct {
}

func (m MusicbrainzProvider) ID() string {
	//TODO implement me
	panic("implement me")
}

func (m MusicbrainzProvider) Name() string {
	//TODO implement me
	panic("implement me")
}

func (m MusicbrainzProvider) Supports(op Operation) bool {
	return slices.Contains(OpList, op)
}

func (m MusicbrainzProvider) Search(ctx context.Context) ([]download.SearchCandidate, error) {
	//TODO implement me
	panic("implement me")
}

func (m MusicbrainzProvider) Lookup(ctx context.Context) (*download.SearchCandidate, error) {
	//TODO implement me
	panic("implement me")
}
