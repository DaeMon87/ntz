package collection

import (
	"context"
	"fmt"
	"strings"

	"github.com/DaeMon87/coretoolkit/logger"
	"github.com/DaeMon87/ntz/src/config"
)

type CollectionService struct {
	Config config.NtzConfig
	Logger logger.Logger
	Store  Store
}

func InitCollectionService(cfg config.NtzConfig, log logger.Logger) (*CollectionService, error) {
	store, err := NewSQLiteStore(cfg.GetSQLitePath())
	if err != nil {
		return nil, err
	}
	return &CollectionService{
		Config: cfg,
		Logger: log,
		Store:  store,
	}, nil
}

func (cs *CollectionService) Close() error {
	if cs.Store == nil {
		return nil
	}
	return cs.Store.Close()
}

// EnsureHierarchy finds-or-creates artist and album, then upserts the track.
func (cs *CollectionService) EnsureHierarchy(ctx context.Context, artistName, albumName string, track Track) (int64, error) {
	artistName = strings.TrimSpace(artistName)
	albumName = strings.TrimSpace(albumName)
	if artistName == "" {
		return 0, fmt.Errorf("artist name is required")
	}
	if albumName == "" {
		return 0, fmt.Errorf("album name is required")
	}
	if strings.TrimSpace(track.FilePath) == "" {
		return 0, fmt.Errorf("track file_path is required")
	}

	artistID, err := cs.Store.UpsertArtist(ctx, Artist{Name: artistName})
	if err != nil {
		return 0, fmt.Errorf("ensure artist: %w", err)
	}

	albumID, err := cs.Store.UpsertAlbum(ctx, Album{
		Name:     albumName,
		ArtistID: artistID,
		Year:     track.Year,
	})
	if err != nil {
		return 0, fmt.Errorf("ensure album: %w", err)
	}

	track.ArtistID = artistID
	track.AlbumID = albumID
	trackID, err := cs.Store.UpsertTrack(ctx, track)
	if err != nil {
		return 0, fmt.Errorf("ensure track: %w", err)
	}
	return trackID, nil
}

func (cs *CollectionService) ListArtists(ctx context.Context) ([]Artist, error) {
	return cs.Store.ListArtists(ctx)
}

func (cs *CollectionService) ListAlbums(ctx context.Context) ([]Album, error) {
	return cs.Store.ListAlbums(ctx)
}

func (cs *CollectionService) ListTracks(ctx context.Context) ([]Track, error) {
	return cs.Store.ListTracks(ctx)
}

func (cs *CollectionService) GetArtist(ctx context.Context, id int64) (Artist, error) {
	return cs.Store.GetArtist(ctx, id)
}

func (cs *CollectionService) GetAlbum(ctx context.Context, id int64) (Album, error) {
	return cs.Store.GetAlbum(ctx, id)
}

func (cs *CollectionService) GetTrack(ctx context.Context, id int64) (Track, error) {
	return cs.Store.GetTrack(ctx, id)
}

func (cs *CollectionService) RateArtist(ctx context.Context, id int64, r Rating) error {
	return cs.Store.SetArtistRating(ctx, id, r)
}

func (cs *CollectionService) RateAlbum(ctx context.Context, id int64, r Rating) error {
	return cs.Store.SetAlbumRating(ctx, id, r)
}

func (cs *CollectionService) RateTrack(ctx context.Context, id int64, r Rating) error {
	return cs.Store.SetTrackRating(ctx, id, r)
}

func (cs *CollectionService) SearchTracks(ctx context.Context, query string) ([]Track, error) {
	return cs.Store.SearchTracks(ctx, query)
}

func (cs *CollectionService) DeleteTrack(ctx context.Context, id int64) error {
	return cs.Store.DeleteTrack(ctx, id)
}
