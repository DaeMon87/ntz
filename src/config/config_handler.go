package config

import (
	cfg "github.com/DaeMon87/coretoolkit/config"
	"github.com/DaeMon87/coretoolkit/logger"
)

const (
	KeyLogLevel string = "LogLevel"

	DefaultApplicationName string = "Ntz"
	DefaultListenPort      string = "8000"
	DefaultLogLevel        int    = 2 // INFO
)

type NtzConfig struct {
	Core  cfg.CoreSettings
	store *cfg.Store
}

func (c NtzConfig) GetLogLevel() string {
	loglevel := c.store.GetString(KeyLogLevel, "INFO")
	if _, ok := logger.LogLevel[loglevel]; ok {
		return loglevel
	}
	return "INFO"
}

func LoadConfig(caller, override string) (NtzConfig, error) {
	store, err := cfg.Load(caller, override)
	if err != nil {
		return NtzConfig{}, err
	}

	return NtzConfig{
		Core:  store.ParseCoreSettings(DefaultApplicationName, DefaultListenPort, DefaultLogLevel),
		store: store,
	}, nil
}
