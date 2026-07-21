package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/DaeMon87/coretoolkit/src/logger"
	cfg "github.com/DaeMon87/ntz/src/config"
	"github.com/DaeMon87/ntz/src/controllers"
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

	logLevel := cfg.GetLogLevel()

	sLogger := logger.NewStdLogger(logLevel)
	sLogger.Info(fmt.Sprintf("%s Starting up...", config.Core.ApplicationName))
	sLogger.Info("App Version: ", Version)
	sLogger.Info("Commit SHA: ", CommitSHA)

	controller, err := controllers.InitSiteController(config, sLogger)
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
