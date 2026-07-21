package config

import (
	"log"

	cfg "github.com/DaeMon87/coretoolkit/src/ConfigurationSupport"
	"github.com/DaeMon87/coretoolkit/src/logger"
)

const (
	KeyApplicationName string = "ApplicationName"
	KeyListenPort      string = "NtzPort"
	KeyLogLevel        string = "LogLevel"

	DefaultapplicationName string = "Ntz"
	DefaultListenPort      string = "8000"
)

type NtzConfig struct {
	Core cfg.ConfigSettingsCore
}

func parseConfig() NtzConfig {
	var config NtzConfig

	config.Core.ApplicationName = cfg.GetString(KeyApplicationName, DefaultapplicationName)
	config.Core.ListeningPort = cfg.GetString(KeyListenPort, DefaultListenPort)

	return config
}

func GetLogLevel() string {
	loglevel := cfg.GetString(KeyLogLevel, "INFO")
	if _, ok := logger.LogLevel[loglevel]; ok {
		return loglevel
	}
	return "INFO"
}

func LoadConfig(caller, override string) (NtzConfig, error) {
	err := cfg.InitialRead(caller, override)
	if err != nil {
		log.Fatal("Configuration error:", err)
		return NtzConfig{}, err
	}

	return parseConfig(), nil
}
