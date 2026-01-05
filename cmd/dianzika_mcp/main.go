package main

import (
	"net/http"
	"os"

	"github.com/charmbracelet/log"
	mcputils "github.com/ownkng/dianzika/internal/mcp"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	logger := log.New(os.Stdout)
	service, err := mcputils.CreateFlashcardService(logger)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "Chinese flashcard practise // 练习电子学卡",
		Title:   "Chinese flashcard practise // 练习电子学卡",
		Version: "1.0.0",
	}, nil)

	if err != nil {
		logger.Fatalf("failed to create flashcard service: %v", err)
	}

	//* Flashcards
	mcp.AddTool(server, &mcp.Tool{Name: "get_random_flashcard", Description: "Returns a random flashcard - including the Chinese character, PinYin and English translation"}, service.GetRandomFlashCard)
	mcp.AddTool(server, &mcp.Tool{Name: "get_random_flashcard_from_collection", Description: "Returns a random flashcard - including the Chinese character, PinYin and English translation - from the specified collection"}, service.GetRandomFlashCardFromCollection)
	mcp.AddTool(server, &mcp.Tool{Name: "get_flashcard_by_id", Description: "Returns a flashcard - including the Chinese character, PinYin and English translation - with the provided ID"}, service.GetFlashCardById)
	mcp.AddTool(server, &mcp.Tool{Name: "create_flashcard", Description: "Created a new flashcard in the system"}, service.CreateFlashcard)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_flashcard", Description: "Removes a flashcard with the provided ID from the system"}, service.GetFlashCardById)

	//* Search
	mcp.AddTool(server, &mcp.Tool{Name: "search_flashcards_by_english_definition", Description: "Searches saved flashcards by the English definition"}, service.SearchFlashCardsByEnglishDefinition)
	mcp.AddTool(server, &mcp.Tool{Name: "search_flashcards_by_chinese_character", Description: "Searches saved flashcards by Chinese character"}, service.SearchFlashCardsByChinese)

	//* Collections
	mcp.AddTool(server, &mcp.Tool{Name: "get_collections", Description: "Returns all the flashcard collections"}, service.GetCollections)
	mcp.AddTool(server, &mcp.Tool{Name: "get_collection_by_id", Description: "Returns the collection and flashcards of the provided ID. The flashcards also include example sentences."}, service.GetCollectionById)
	mcp.AddTool(server, &mcp.Tool{Name: "create_collection", Description: "Creates a new flashcard collection with the name provided. Returns the ID of the new collection."}, service.CreateCollection)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_collection", Description: "Deletes the flashcard collection with the provided ID"}, service.DeleteCollection)

	//* Cards in collections
	mcp.AddTool(server, &mcp.Tool{Name: "add_cards_to_collection", Description: "Takes an array of existing card IDs and adds these cards to the specified flashcard collection"}, service.AddCardsToCollection)
	mcp.AddTool(server, &mcp.Tool{Name: "remove_cards_from_collection", Description: "Takes an array of existing card IDs and deletes these cards from the specified flashcard collection"}, service.RemoveCardsFromCollection)

	//* Attempts
	mcp.AddTool(server, &mcp.Tool{Name: "get_flashcard_attempts", Description: "Returns a scorecard of the number of times the user has practised this card and the percentage of correct attempts"}, service.GetAttempts)
	mcp.AddTool(server, &mcp.Tool{Name: "mark_card", Description: "Used to record another attempt to identify the chinese character on the card"}, service.Mark)

	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		return server
	}, nil)

	log.Printf("MCP server listening on %s", ":8080")

	if err := http.ListenAndServe(
		":8080",
		handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}

}
