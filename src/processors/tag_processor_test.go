package processors

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/DaeMon87/ntz/src/entities"
)

func TestWriteAndReadAudioTags_roundTrip(t *testing.T) {
	path := createTempMP3(t)

	cover := []byte{0xFF, 0xD8, 0xFF, 0xD9} // minimal JPEG markers
	want := entities.AudioMetadata{
		Title:       "Test Title",
		Artist:      "Test Artist",
		Album:       "Test Album",
		AlbumArtist: "Test Album Artist",
		Year:        "2024",
		Genre:       "Electronic",
		Track:       "3/12",
		Comment:     "hello tags",
		CoverArt: &entities.CoverArt{
			MimeType:    "image/jpeg",
			Description: "Front cover",
			Data:        cover,
		},
	}

	if err := WriteAudioTags(path, want); err != nil {
		t.Fatalf("WriteAudioTags: %v", err)
	}

	got, err := ReadAudioTags(path)
	if err != nil {
		t.Fatalf("ReadAudioTags: %v", err)
	}

	assertCoreMetadata(t, got, want)
	if got.CoverArt == nil {
		t.Fatal("expected cover art, got nil")
	}
	if got.CoverArt.MimeType != want.CoverArt.MimeType {
		t.Errorf("cover mime: got %q want %q", got.CoverArt.MimeType, want.CoverArt.MimeType)
	}
	if got.CoverArt.Description != want.CoverArt.Description {
		t.Errorf("cover description: got %q want %q", got.CoverArt.Description, want.CoverArt.Description)
	}
	if !bytes.Equal(got.CoverArt.Data, want.CoverArt.Data) {
		t.Errorf("cover data mismatch: got %v want %v", got.CoverArt.Data, want.CoverArt.Data)
	}
}

func TestWriteAudioTags_partialUpdateLeavesExistingFields(t *testing.T) {
	path := createTempMP3(t)

	if err := WriteAudioTags(path, entities.AudioMetadata{
		Title:  "Keep Me",
		Artist: "Original Artist",
	}); err != nil {
		t.Fatalf("initial WriteAudioTags: %v", err)
	}

	if err := WriteAudioTags(path, entities.AudioMetadata{
		Artist: "Updated Artist",
	}); err != nil {
		t.Fatalf("partial WriteAudioTags: %v", err)
	}

	got, err := ReadAudioTags(path)
	if err != nil {
		t.Fatalf("ReadAudioTags: %v", err)
	}

	if got.Title != "Keep Me" {
		t.Errorf("title should be unchanged: got %q", got.Title)
	}
	if got.Artist != "Updated Artist" {
		t.Errorf("artist: got %q want %q", got.Artist, "Updated Artist")
	}
}

func TestReadAudioTags_missingFile(t *testing.T) {
	_, err := ReadAudioTags(filepath.Join(t.TempDir(), "missing.mp3"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestWriteAudioTags_unsupportedExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "track.flac")
	if err := os.WriteFile(path, []byte("fake"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	err := WriteAudioTags(path, entities.AudioMetadata{Title: "Nope"})
	if err == nil {
		t.Fatal("expected error for non-mp3 path")
	}
}

func TestReadAudioTags_unsupportedExtension(t *testing.T) {
	_, err := ReadAudioTags("song.wav")
	if err == nil {
		t.Fatal("expected error for non-mp3 path")
	}
}

func createTempMP3(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "track.mp3")
	// Dummy payload (>= 10 bytes so id3v2 can probe for a tag header).
	payload := make([]byte, 64)
	payload[0], payload[1], payload[2] = 0xFF, 0xFB, 0x90
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatalf("create temp mp3: %v", err)
	}
	return path
}

func assertCoreMetadata(t *testing.T, got, want entities.AudioMetadata) {
	t.Helper()
	if got.Title != want.Title {
		t.Errorf("title: got %q want %q", got.Title, want.Title)
	}
	if got.Artist != want.Artist {
		t.Errorf("artist: got %q want %q", got.Artist, want.Artist)
	}
	if got.Album != want.Album {
		t.Errorf("album: got %q want %q", got.Album, want.Album)
	}
	if got.AlbumArtist != want.AlbumArtist {
		t.Errorf("album artist: got %q want %q", got.AlbumArtist, want.AlbumArtist)
	}
	if got.Year != want.Year {
		t.Errorf("year: got %q want %q", got.Year, want.Year)
	}
	if got.Genre != want.Genre {
		t.Errorf("genre: got %q want %q", got.Genre, want.Genre)
	}
	if got.Track != want.Track {
		t.Errorf("track: got %q want %q", got.Track, want.Track)
	}
	if got.Comment != want.Comment {
		t.Errorf("comment: got %q want %q", got.Comment, want.Comment)
	}
}
