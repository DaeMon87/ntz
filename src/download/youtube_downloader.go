package download

import (
	"context"
)

const (
	YTDownloaderName = "Youtube Downloader"
	YTQueryString    = "ytsearch%d:%s"
)

type YoutubeDownloaderService struct {
	id string
}

func (y YoutubeDownloaderService) ID() string {
	return y.id
}

func (y YoutubeDownloaderService) Name() string {
	return YTDownloaderName
}

func (y YoutubeDownloaderService) ProcessDownload(ctx context.Context) bool {
	//TODO implement me
	panic("implement me")
}

func (y YoutubeDownloaderService) FindCandidates(ctx context.Context, query string) ([]SearchCandidate, error) {
	//TODO implement me
	panic("implement me")
}
