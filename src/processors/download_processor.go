package processors

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/wader/goutubedl"
)

func ExecuteYTDownload(url, output string) error {

	// TODO: hard set path to yt-dlp
	goutubedl.Path = "/usr/bin/yt-dlp"

	result, err := goutubedl.New(context.Background(), url, goutubedl.Options{})
	if err != nil {
		log.Printf("Error occured creating download meta: %s", err)
		return err
	}
	downloadResult, err := result.Download(context.Background(), "bestaudio/best")
	if err != nil {
		log.Printf("Error occured downloading data : %s", err)
		return err
	}
	defer downloadResult.Close()
	f, err := os.Create(output)
	if err != nil {
		log.Printf("Error occured creating output file: %s", err)
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, downloadResult)
	if err != nil {
		log.Printf("Error occured saving download: %s", err)
		return err
	}

	return nil
}
