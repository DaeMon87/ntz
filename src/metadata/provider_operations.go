package metadata

type Operation int

const (
	OperationUnknown     Operation = iota // 0 (Good practice to reserve 0 for invalid/unset state)
	OperationSongData                     // 1
	OperationArtistData                   // 2
	OperationAlbumData                    // 3
	OperationArtworkData                  // 4
)
