package collection

import "context"

type Store interface {
	Close() error

	// Artists
	UpsertArtist(ctx context.Context, a Artist) (int64, error)
	GetArtist(ctx context.Context, id int64) (Artist, error)
	ListArtists(ctx context.Context) ([]Artist, error)
	DeleteArtist(ctx context.Context, id int64) error
	SetArtistRating(ctx context.Context, id int64, r Rating) error

	// Albums
	UpsertAlbum(ctx context.Context, a Album) (int64, error)
	GetAlbum(ctx context.Context, id int64) (Album, error)
	ListAlbums(ctx context.Context) ([]Album, error)
	ListAlbumsByArtist(ctx context.Context, artistID int64) ([]Album, error)
	DeleteAlbum(ctx context.Context, id int64) error
	SetAlbumRating(ctx context.Context, id int64, r Rating) error

	// Tracks
	UpsertTrack(ctx context.Context, t Track) (int64, error)
	GetTrack(ctx context.Context, id int64) (Track, error)
	ListTracks(ctx context.Context) ([]Track, error)
	ListTracksByAlbum(ctx context.Context, albumID int64) ([]Track, error)
	DeleteTrack(ctx context.Context, id int64) error
	SetTrackRating(ctx context.Context, id int64, r Rating) error
	SearchTracks(ctx context.Context, query string) ([]Track, error)
}
