package collection

import "time"

// Rating is 1–5 when set; 0 means unrated.
type Rating int

const (
	RatingUnrated Rating = 0
	RatingMin     Rating = 1
	RatingMax     Rating = 5
)

func (r Rating) Valid() bool {
	return r == RatingUnrated || (r >= RatingMin && r <= RatingMax)
}

type Artist struct {
	ID        int64
	Name      string
	ImagePath string // local path or URL; empty if none
	Rating    Rating
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Album struct {
	ID        int64
	Name      string
	ArtistID  int64
	Year      string
	CoverPath string
	Rating    Rating
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Track struct {
	ID          int64
	FilePath    string
	Title       string
	ArtistID    int64
	AlbumID     int64
	DurationSec int // 0 if unknown
	Year        string
	Genre       string
	TrackNum    string // e.g. "3" or "3/12"
	Comment     string
	Rating      Rating
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
