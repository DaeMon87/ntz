package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/DaeMon87/coretoolkit/logger"
	"github.com/DaeMon87/ntz/src/collection"
	cfg "github.com/DaeMon87/ntz/src/config"
	"github.com/DaeMon87/ntz/src/web"
)

var (
	Version   = "DEV"
	CommitSHA = "UNKNOWN"
)

func main() {

	prefix := flag.String("config", "", "Config Override File")
	flag.Parse()

	config, err := cfg.LoadConfig(os.Args[0], *prefix)
	if err != nil {
		log.Fatal("Configuration error:", err)
	}

	logLevel := config.GetLogLevel()

	sLogger := logger.NewStdLogger(logLevel)
	sLogger.Info(fmt.Sprintf("%s Starting up...", config.Core.ApplicationName))
	sLogger.Info("App Version: ", Version)
	sLogger.Info("Commit SHA: ", CommitSHA)

	collectionSvc, err := collection.InitCollectionService(config, sLogger)
	if err != nil {
		log.Fatal("Collection Startup Error:", err)
	}
	defer func() {
		if err := collectionSvc.Close(); err != nil {
			sLogger.Error("Collection close error:", err)
		}
	}()
	sLogger.Info("SQLite store ready at ", config.GetSQLitePath())

	controller, err := web.InitSiteController(config, sLogger)
	if err != nil {
		sLogger.Error("Controller Startup Error:", err)
	}

	// Exit Catcher
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Startup web server
	go controller.Start()

	<-ctx.Done()
	sLogger.Info("shutdown signalled...")
	shutdown()
	sLogger.Info("shutdown complete->")
}

func shutdown() {
	// Close connections
}
