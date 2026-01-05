package main

import (
	"github.com/charmbracelet/log"
	"github.com/ownkng/dianzika/internal/database"
)

func main() {
	err := database.Migrate()

	if err != nil {
		panic(err)
	}

	log.Info("Migrations applied successfully")
}
