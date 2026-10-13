package collection

import (
	"github.com/DaeMon87/coretoolkit/src/logger"
	"github.com/DaeMon87/ntz/src/config"
)

type CollectionService struct {
	Config config.NtzConfig
	Logger logger.Logger
}

func InitCollectionService(config config.NtzConfig, logger logger.Logger) (*CollectionService, error) {

	return &CollectionService{
		Config: config,
		Logger: logger,
	}, nil
}
