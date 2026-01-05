package main

import (
	"github.com/charmbracelet/log"
	"github.com/ownkng/dianzika/internal/database"
)

func main() {
	err := database.SeedDatabase()

	if err != nil {
		panic(err)
	}

	log.Info("Database seeded successfully")
}
