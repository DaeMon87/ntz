package collection

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSQLiteStoreHierarchyAndRating(t *testing.T) {
	dir := t.TempDir()
	store, err := NewSQLiteStore(filepath.Join(dir, "ntz.db"))
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	ctx := context.Background()
	cs := &CollectionService{Store: store}

	trackID, err := cs.EnsureHierarchy(ctx, "Circuit Bloom", "Afterglow Protocols", Track{
		FilePath: "/music/neon-drift.mp3",
		Title:    "Neon Drift",
		Year:     "2026",
		Genre:    "Synthwave",
	})
	if err != nil {
		t.Fatalf("EnsureHierarchy: %v", err)
	}
	if trackID == 0 {
		t.Fatal("expected non-zero track id")
	}

	track, err := store.GetTrack(ctx, trackID)
	if err != nil {
		t.Fatalf("GetTrack: %v", err)
	}
	if track.Title != "Neon Drift" {
		t.Fatalf("title: got %q", track.Title)
	}

	if err := store.SetArtistRating(ctx, track.ArtistID, 4); err != nil {
		t.Fatalf("SetArtistRating: %v", err)
	}
	artist, err := store.GetArtist(ctx, track.ArtistID)
	if err != nil {
		t.Fatalf("GetArtist: %v", err)
	}
	if artist.Rating != 4 {
		t.Fatalf("artist rating: got %d want 4", artist.Rating)
	}

	// Re-ingest should preserve artist rating.
	_, err = cs.EnsureHierarchy(ctx, "Circuit Bloom", "Afterglow Protocols", Track{
		FilePath: "/music/neon-drift.mp3",
		Title:    "Neon Drift",
		Year:     "2026",
	})
	if err != nil {
		t.Fatalf("EnsureHierarchy upsert: %v", err)
	}
	artist, err = store.GetArtist(ctx, track.ArtistID)
	if err != nil {
		t.Fatalf("GetArtist after upsert: %v", err)
	}
	if artist.Rating != 4 {
		t.Fatalf("artist rating wiped: got %d want 4", artist.Rating)
	}

	if err := store.SetTrackRating(ctx, trackID, 6); err == nil {
		t.Fatal("expected invalid rating error")
	}
}
