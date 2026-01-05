package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ownkng/dianzika/internal/collections"
)

func start_cli() error {

	//* CLI
	f, err := tea.LogToFile("debug.log", "debug")

	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()

	app, err := collections.CreateApplication()

	if err != nil {
		return err
	}

	programme := tea.NewProgram(app, tea.WithAltScreen())

	_, err = programme.Run()

	return err
}

func main() {
	err := start_cli()

	if err != nil {
		fmt.Printf("Failed to start CLI")
		os.Exit(1)
	}
}
