package mcputils

import (
	"github.com/charmbracelet/log"
	"github.com/ownkng/dianzika/internal/database"
)

type FlashcardService struct {
	db     *database.FlashCardStore
	logger *log.Logger
}

func CreateFlashcardService(logger *log.Logger) (*FlashcardService, error) {
	db, err := database.CreateStore()

	if err != nil {
		return nil, err
	}

	return &FlashcardService{
		db:     &db,
		logger: logger,
	}, nil
}
