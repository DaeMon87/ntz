package metadata

type CoverArt struct {
	MimeType    string
	Description string
	Data        []byte
}

type AudioMetadata struct {
	Title       string
	Artist      string
	Album       string
	AlbumArtist string
	Year        string
	Genre       string
	Track       string // e.g. "3" or "3/12"
	Comment     string
	CoverArt    *CoverArt
}
