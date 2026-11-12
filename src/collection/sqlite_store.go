package collection

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(path string) (*SQLiteStore, error) {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLiteStore) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLiteStore) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS artists (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			name       TEXT NOT NULL COLLATE NOCASE UNIQUE,
			image_path TEXT NOT NULL DEFAULT '',
			rating     INTEGER NOT NULL DEFAULT 0
			           CHECK (rating BETWEEN 0 AND 5),
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS albums (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			name       TEXT NOT NULL COLLATE NOCASE,
			artist_id  INTEGER NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
			year       TEXT NOT NULL DEFAULT '',
			cover_path TEXT NOT NULL DEFAULT '',
			rating     INTEGER NOT NULL DEFAULT 0
			           CHECK (rating BETWEEN 0 AND 5),
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE (artist_id, name)
		);

		CREATE TABLE IF NOT EXISTS tracks (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			file_path    TEXT NOT NULL UNIQUE,
			title        TEXT NOT NULL DEFAULT '',
			artist_id    INTEGER NOT NULL REFERENCES artists(id) ON DELETE RESTRICT,
			album_id     INTEGER NOT NULL REFERENCES albums(id) ON DELETE RESTRICT,
			duration_sec INTEGER NOT NULL DEFAULT 0,
			year         TEXT NOT NULL DEFAULT '',
			genre        TEXT NOT NULL DEFAULT '',
			track_num    TEXT NOT NULL DEFAULT '',
			comment      TEXT NOT NULL DEFAULT '',
			rating       INTEGER NOT NULL DEFAULT 0
			             CHECK (rating BETWEEN 0 AND 5),
			created_at   TEXT NOT NULL,
			updated_at   TEXT NOT NULL
		);

		CREATE INDEX IF NOT EXISTS idx_albums_artist ON albums(artist_id);
		CREATE INDEX IF NOT EXISTS idx_tracks_artist ON tracks(artist_id);
		CREATE INDEX IF NOT EXISTS idx_tracks_album  ON tracks(album_id);
		CREATE INDEX IF NOT EXISTS idx_tracks_genre  ON tracks(genre);
	`)
	if err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	return nil
}

func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func validateRating(r Rating) error {
	if !r.Valid() {
		return fmt.Errorf("rating must be 0 (unrated) or between %d and %d", RatingMin, RatingMax)
	}
	return nil
}

// --- Artists ---

func (s *SQLiteStore) UpsertArtist(ctx context.Context, a Artist) (int64, error) {
	if strings.TrimSpace(a.Name) == "" {
		return 0, fmt.Errorf("artist name is required")
	}
	if err := validateRating(a.Rating); err != nil {
		return 0, err
	}
	now := nowUTC()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO artists (name, image_path, rating, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			image_path = CASE
				WHEN excluded.image_path = '' THEN artists.image_path
				ELSE excluded.image_path
			END,
			rating = CASE
				WHEN excluded.rating = 0 THEN artists.rating
				ELSE excluded.rating
			END,
			updated_at = excluded.updated_at
	`, a.Name, a.ImagePath, int(a.Rating), now, now)
	if err != nil {
		return 0, fmt.Errorf("upsert artist: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("upsert artist id: %w", err)
	}
	// ON CONFLICT update may return 0 from LastInsertId; look up by name.
	if id == 0 {
		err = s.db.QueryRowContext(ctx, `SELECT id FROM artists WHERE name = ? COLLATE NOCASE`, a.Name).Scan(&id)
		if err != nil {
			return 0, fmt.Errorf("upsert artist lookup: %w", err)
		}
	}
	return id, nil
}

func (s *SQLiteStore) GetArtist(ctx context.Context, id int64) (Artist, error) {
	var a Artist
	var created, updated string
	var rating int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, image_path, rating, created_at, updated_at
		FROM artists WHERE id = ?
	`, id).Scan(&a.ID, &a.Name, &a.ImagePath, &rating, &created, &updated)
	if err != nil {
		return Artist{}, fmt.Errorf("get artist: %w", err)
	}
	a.Rating = Rating(rating)
	a.CreatedAt = parseTime(created)
	a.UpdatedAt = parseTime(updated)
	return a, nil
}

func (s *SQLiteStore) ListArtists(ctx context.Context) ([]Artist, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, image_path, rating, created_at, updated_at
		FROM artists ORDER BY name COLLATE NOCASE
	`)
	if err != nil {
		return nil, fmt.Errorf("list artists: %w", err)
	}
	defer rows.Close()
	return scanArtists(rows)
}

func (s *SQLiteStore) DeleteArtist(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM artists WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete artist: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete artist rows: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("delete artist: not found")
	}
	return nil
}

func (s *SQLiteStore) SetArtistRating(ctx context.Context, id int64, r Rating) error {
	return s.setRating(ctx, "artists", id, r)
}

func scanArtists(rows *sql.Rows) ([]Artist, error) {
	var out []Artist
	for rows.Next() {
		var a Artist
		var created, updated string
		var rating int
		if err := rows.Scan(&a.ID, &a.Name, &a.ImagePath, &rating, &created, &updated); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		a.Rating = Rating(rating)
		a.CreatedAt = parseTime(created)
		a.UpdatedAt = parseTime(updated)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list artists rows: %w", err)
	}
	return out, nil
}

// --- Albums ---

func (s *SQLiteStore) UpsertAlbum(ctx context.Context, a Album) (int64, error) {
	if strings.TrimSpace(a.Name) == "" {
		return 0, fmt.Errorf("album name is required")
	}
	if a.ArtistID == 0 {
		return 0, fmt.Errorf("album artist_id is required")
	}
	if err := validateRating(a.Rating); err != nil {
		return 0, err
	}
	now := nowUTC()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO albums (name, artist_id, year, cover_path, rating, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(artist_id, name) DO UPDATE SET
			year = CASE WHEN excluded.year = '' THEN albums.year ELSE excluded.year END,
			cover_path = CASE
				WHEN excluded.cover_path = '' THEN albums.cover_path
				ELSE excluded.cover_path
			END,
			rating = CASE
				WHEN excluded.rating = 0 THEN albums.rating
				ELSE excluded.rating
			END,
			updated_at = excluded.updated_at
	`, a.Name, a.ArtistID, a.Year, a.CoverPath, int(a.Rating), now, now)
	if err != nil {
		return 0, fmt.Errorf("upsert album: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("upsert album id: %w", err)
	}
	if id == 0 {
		err = s.db.QueryRowContext(ctx, `
			SELECT id FROM albums WHERE artist_id = ? AND name = ? COLLATE NOCASE
		`, a.ArtistID, a.Name).Scan(&id)
		if err != nil {
			return 0, fmt.Errorf("upsert album lookup: %w", err)
		}
	}
	return id, nil
}

func (s *SQLiteStore) GetAlbum(ctx context.Context, id int64) (Album, error) {
	var a Album
	var created, updated string
	var rating int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, artist_id, year, cover_path, rating, created_at, updated_at
		FROM albums WHERE id = ?
	`, id).Scan(&a.ID, &a.Name, &a.ArtistID, &a.Year, &a.CoverPath, &rating, &created, &updated)
	if err != nil {
		return Album{}, fmt.Errorf("get album: %w", err)
	}
	a.Rating = Rating(rating)
	a.CreatedAt = parseTime(created)
	a.UpdatedAt = parseTime(updated)
	return a, nil
}

func (s *SQLiteStore) ListAlbums(ctx context.Context) ([]Album, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, artist_id, year, cover_path, rating, created_at, updated_at
		FROM albums ORDER BY name COLLATE NOCASE
	`)
	if err != nil {
		return nil, fmt.Errorf("list albums: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}

func (s *SQLiteStore) ListAlbumsByArtist(ctx context.Context, artistID int64) ([]Album, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, artist_id, year, cover_path, rating, created_at, updated_at
		FROM albums WHERE artist_id = ? ORDER BY name COLLATE NOCASE
	`, artistID)
	if err != nil {
		return nil, fmt.Errorf("list albums by artist: %w", err)
	}
	defer rows.Close()
	return scanAlbums(rows)
}

func (s *SQLiteStore) DeleteAlbum(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM albums WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete album: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete album rows: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("delete album: not found")
	}
	return nil
}

func (s *SQLiteStore) SetAlbumRating(ctx context.Context, id int64, r Rating) error {
	return s.setRating(ctx, "albums", id, r)
}

func scanAlbums(rows *sql.Rows) ([]Album, error) {
	var out []Album
	for rows.Next() {
		var a Album
		var created, updated string
		var rating int
		if err := rows.Scan(&a.ID, &a.Name, &a.ArtistID, &a.Year, &a.CoverPath, &rating, &created, &updated); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		a.Rating = Rating(rating)
		a.CreatedAt = parseTime(created)
		a.UpdatedAt = parseTime(updated)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list albums rows: %w", err)
	}
	return out, nil
}

// --- Tracks ---

func (s *SQLiteStore) UpsertTrack(ctx context.Context, t Track) (int64, error) {
	if strings.TrimSpace(t.FilePath) == "" {
		return 0, fmt.Errorf("track file_path is required")
	}
	if t.ArtistID == 0 {
		return 0, fmt.Errorf("track artist_id is required")
	}
	if t.AlbumID == 0 {
		return 0, fmt.Errorf("track album_id is required")
	}
	if err := validateRating(t.Rating); err != nil {
		return 0, err
	}
	now := nowUTC()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO tracks (
			file_path, title, artist_id, album_id, duration_sec,
			year, genre, track_num, comment, rating, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(file_path) DO UPDATE SET
			title = excluded.title,
			artist_id = excluded.artist_id,
			album_id = excluded.album_id,
			duration_sec = excluded.duration_sec,
			year = excluded.year,
			genre = excluded.genre,
			track_num = excluded.track_num,
			comment = excluded.comment,
			rating = CASE
				WHEN excluded.rating = 0 THEN tracks.rating
				ELSE excluded.rating
			END,
			updated_at = excluded.updated_at
	`, t.FilePath, t.Title, t.ArtistID, t.AlbumID, t.DurationSec,
		t.Year, t.Genre, t.TrackNum, t.Comment, int(t.Rating), now, now)
	if err != nil {
		return 0, fmt.Errorf("upsert track: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("upsert track id: %w", err)
	}
	if id == 0 {
		err = s.db.QueryRowContext(ctx, `SELECT id FROM tracks WHERE file_path = ?`, t.FilePath).Scan(&id)
		if err != nil {
			return 0, fmt.Errorf("upsert track lookup: %w", err)
		}
	}
	return id, nil
}

func (s *SQLiteStore) GetTrack(ctx context.Context, id int64) (Track, error) {
	var t Track
	var created, updated string
	var rating int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, file_path, title, artist_id, album_id, duration_sec,
		       year, genre, track_num, comment, rating, created_at, updated_at
		FROM tracks WHERE id = ?
	`, id).Scan(
		&t.ID, &t.FilePath, &t.Title, &t.ArtistID, &t.AlbumID, &t.DurationSec,
		&t.Year, &t.Genre, &t.TrackNum, &t.Comment, &rating, &created, &updated,
	)
	if err != nil {
		return Track{}, fmt.Errorf("get track: %w", err)
	}
	t.Rating = Rating(rating)
	t.CreatedAt = parseTime(created)
	t.UpdatedAt = parseTime(updated)
	return t, nil
}

func (s *SQLiteStore) ListTracks(ctx context.Context) ([]Track, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, file_path, title, artist_id, album_id, duration_sec,
		       year, genre, track_num, comment, rating, created_at, updated_at
		FROM tracks ORDER BY title COLLATE NOCASE
	`)
	if err != nil {
		return nil, fmt.Errorf("list tracks: %w", err)
	}
	defer rows.Close()
	return scanTracks(rows)
}

func (s *SQLiteStore) ListTracksByAlbum(ctx context.Context, albumID int64) ([]Track, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, file_path, title, artist_id, album_id, duration_sec,
		       year, genre, track_num, comment, rating, created_at, updated_at
		FROM tracks WHERE album_id = ? ORDER BY track_num, title COLLATE NOCASE
	`, albumID)
	if err != nil {
		return nil, fmt.Errorf("list tracks by album: %w", err)
	}
	defer rows.Close()
	return scanTracks(rows)
}

func (s *SQLiteStore) DeleteTrack(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tracks WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete track: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete track rows: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("delete track: not found")
	}
	return nil
}

func (s *SQLiteStore) SetTrackRating(ctx context.Context, id int64, r Rating) error {
	return s.setRating(ctx, "tracks", id, r)
}

func (s *SQLiteStore) SearchTracks(ctx context.Context, query string) ([]Track, error) {
	q := "%" + strings.TrimSpace(query) + "%"
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.file_path, t.title, t.artist_id, t.album_id, t.duration_sec,
		       t.year, t.genre, t.track_num, t.comment, t.rating, t.created_at, t.updated_at
		FROM tracks t
		LEFT JOIN artists ar ON ar.id = t.artist_id
		LEFT JOIN albums al ON al.id = t.album_id
		WHERE t.title LIKE ? OR ar.name LIKE ? OR al.name LIKE ? OR t.genre LIKE ?
		ORDER BY t.title COLLATE NOCASE
	`, q, q, q, q)
	if err != nil {
		return nil, fmt.Errorf("search tracks: %w", err)
	}
	defer rows.Close()
	return scanTracks(rows)
}

func scanTracks(rows *sql.Rows) ([]Track, error) {
	var out []Track
	for rows.Next() {
		var t Track
		var created, updated string
		var rating int
		if err := rows.Scan(
			&t.ID, &t.FilePath, &t.Title, &t.ArtistID, &t.AlbumID, &t.DurationSec,
			&t.Year, &t.Genre, &t.TrackNum, &t.Comment, &rating, &created, &updated,
		); err != nil {
			return nil, fmt.Errorf("scan track: %w", err)
		}
		t.Rating = Rating(rating)
		t.CreatedAt = parseTime(created)
		t.UpdatedAt = parseTime(updated)
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list tracks rows: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) setRating(ctx context.Context, table string, id int64, r Rating) error {
	if err := validateRating(r); err != nil {
		return err
	}
	var q string
	switch table {
	case "artists":
		q = `UPDATE artists SET rating = ?, updated_at = ? WHERE id = ?`
	case "albums":
		q = `UPDATE albums SET rating = ?, updated_at = ? WHERE id = ?`
	case "tracks":
		q = `UPDATE tracks SET rating = ?, updated_at = ? WHERE id = ?`
	default:
		return fmt.Errorf("set rating: unknown table %q", table)
	}
	res, err := s.db.ExecContext(ctx, q, int(r), nowUTC(), id)
	if err != nil {
		return fmt.Errorf("set %s rating: %w", table, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("set %s rating rows: %w", table, err)
	}
	if n == 0 {
		return fmt.Errorf("set %s rating: not found", table)
	}
	return nil
}
