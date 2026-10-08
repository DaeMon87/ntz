package processors

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/DaeMon87/ntz/src/entities"
	"github.com/bogem/id3v2/v2"
)

// ReadAudioTags extracts ID3 metadata from an MP3 file at path.
func ReadAudioTags(path string) (entities.AudioMetadata, error) {
	if err := validateMP3Path(path); err != nil {
		return entities.AudioMetadata{}, err
	}

	tag, err := id3v2.Open(path, id3v2.Options{Parse: true})
	if err != nil {
		return entities.AudioMetadata{}, fmt.Errorf("open audio tags: %w", err)
	}
	defer tag.Close()

	meta := entities.AudioMetadata{
		Title:       tag.Title(),
		Artist:      tag.Artist(),
		Album:       tag.Album(),
		AlbumArtist: tag.GetTextFrame(tag.CommonID("Band/Orchestra/Accompaniment")).Text,
		Year:        tag.Year(),
		Genre:       tag.Genre(),
		Track:       tag.GetTextFrame(tag.CommonID("Track number/Position in set")).Text,
		Comment:     firstComment(tag),
		CoverArt:    firstCoverArt(tag),
	}

	return meta, nil
}

// WriteAudioTags applies non-empty fields from meta onto the MP3 at path.
// Empty strings leave existing tag values unchanged. Cover art is replaced
// only when meta.CoverArt is non-nil.
func WriteAudioTags(path string, meta entities.AudioMetadata) error {
	if err := validateMP3Path(path); err != nil {
		return err
	}

	tag, err := id3v2.Open(path, id3v2.Options{Parse: true})
	if err != nil {
		return fmt.Errorf("open audio tags: %w", err)
	}
	defer tag.Close()

	if meta.Title != "" {
		tag.SetTitle(meta.Title)
	}
	if meta.Artist != "" {
		tag.SetArtist(meta.Artist)
	}
	if meta.Album != "" {
		tag.SetAlbum(meta.Album)
	}
	if meta.AlbumArtist != "" {
		tag.AddTextFrame(
			tag.CommonID("Band/Orchestra/Accompaniment"),
			tag.DefaultEncoding(),
			meta.AlbumArtist,
		)
	}
	if meta.Year != "" {
		tag.SetYear(meta.Year)
	}
	if meta.Genre != "" {
		tag.SetGenre(meta.Genre)
	}
	if meta.Track != "" {
		tag.AddTextFrame(
			tag.CommonID("Track number/Position in set"),
			tag.DefaultEncoding(),
			meta.Track,
		)
	}
	if meta.Comment != "" {
		tag.DeleteFrames(tag.CommonID("Comments"))
		tag.AddCommentFrame(id3v2.CommentFrame{
			Encoding:    tag.DefaultEncoding(),
			Language:    "eng",
			Description: "",
			Text:        meta.Comment,
		})
	}
	if meta.CoverArt != nil {
		mimeType := meta.CoverArt.MimeType
		if mimeType == "" {
			mimeType = "image/jpeg"
		}
		tag.DeleteFrames(tag.CommonID("Attached picture"))
		tag.AddAttachedPicture(id3v2.PictureFrame{
			Encoding:    tag.DefaultEncoding(),
			MimeType:    mimeType,
			PictureType: id3v2.PTFrontCover,
			Description: meta.CoverArt.Description,
			Picture:     meta.CoverArt.Data,
		})
	}

	if err := tag.Save(); err != nil {
		return fmt.Errorf("save audio tags: %w", err)
	}
	return nil
}

func validateMP3Path(path string) error {
	if path == "" {
		return fmt.Errorf("audio path is required")
	}
	if !strings.EqualFold(filepath.Ext(path), ".mp3") {
		return fmt.Errorf("unsupported audio format %q: only .mp3 is supported", filepath.Ext(path))
	}
	return nil
}

func firstComment(tag *id3v2.Tag) string {
	frames := tag.GetFrames(tag.CommonID("Comments"))
	for _, frame := range frames {
		comment, ok := frame.(id3v2.CommentFrame)
		if ok {
			return comment.Text
		}
	}
	return ""
}

func firstCoverArt(tag *id3v2.Tag) *entities.CoverArt {
	frames := tag.GetFrames(tag.CommonID("Attached picture"))
	for _, frame := range frames {
		pic, ok := frame.(id3v2.PictureFrame)
		if !ok {
			continue
		}
		data := make([]byte, len(pic.Picture))
		copy(data, pic.Picture)
		return &entities.CoverArt{
			MimeType:    pic.MimeType,
			Description: pic.Description,
			Data:        data,
		}
	}
	return nil
}
