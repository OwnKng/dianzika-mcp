package mcputils

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ownkng/dianzika/internal/database"
)

// _ Flashcards
type FlashcardIdInput struct {
	ID string `json:"id" jsonschema:"The ID of the flashcard"`
}

type NewFlashCardInput struct {
	English string `json:"english" jsonschema:"The english definition of the flashcard term"`
	Chinese string `json:"chinese" jsonschema:"The Chinese characters of the flashcard"`
	Pinyin  string `json:"pinyin" jsonschema:"The pinyin expression for the character(s), including the tone marks"`
}

type RandomFlashCardFromCollectionInput struct {
	CollectionID string `json:"collection_id" jsonschema:"The ID of collection from which the random flashcard will be drawn"`
}

type FlashcardOutput struct {
	Flashcard database.FlashCardWithSentences `json:"flashcard"`
}

func (s *FlashcardService) GetRandomFlashCard(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
	*mcp.CallToolResult,
	FlashcardOutput,
	error,
) {
	card, err := s.db.GetRandomFlashCard()

	if err != nil {
		return nil, FlashcardOutput{}, err
	}

	return nil, FlashcardOutput{Flashcard: card}, nil
}

func (s *FlashcardService) GetRandomFlashCardFromCollection(ctx context.Context, req *mcp.CallToolRequest, input RandomFlashCardFromCollectionInput) (
	*mcp.CallToolResult,
	FlashcardOutput,
	error,
) {
	card, err := s.db.GetRandomFlashCardFromCollection(input.CollectionID)

	if err != nil {
		return nil, FlashcardOutput{}, err
	}

	return nil, FlashcardOutput{Flashcard: card}, nil
}

func (s *FlashcardService) GetFlashCardById(ctx context.Context, req *mcp.CallToolRequest, input FlashcardIdInput) (
	*mcp.CallToolResult,
	FlashcardOutput,
	error) {
	card, err := s.db.GetFlashCardById(input.ID)

	if err != nil {
		return nil, FlashcardOutput{}, err
	}

	return nil, FlashcardOutput{Flashcard: card}, nil
}

func (s *FlashcardService) CreateFlashcard(ctx context.Context, req *mcp.CallToolRequest, input NewFlashCardInput) (
	*mcp.CallToolResult,
	MessageOutput,
	error) {
	id, err := s.db.CreateFlashcard(database.NewFlashcardStuct{
		English: input.English,
		Chinese: input.Chinese,
		Pinyin:  input.Pinyin,
	})

	if err != nil {
		return nil, MessageOutput{}, err
	}

	return nil, MessageOutput{Message: fmt.Sprintf("Card created with ID %s", id)}, nil
}

func (s *FlashcardService) DeleteFlashcard(ctx context.Context, req *mcp.CallToolRequest, input FlashcardIdInput) (
	*mcp.CallToolResult,
	MessageOutput,
	error) {
	err := s.db.DeleteFlashcard(input.ID)

	if err != nil {
		return nil, MessageOutput{}, err
	}

	return nil, MessageOutput{}, nil
}

// _ Search terms
type SearchInputEnglish struct {
	SearchTerm string `json:"search_term" jsonschema:"search term in english"`
}

type SearchInputChinese struct {
	SearchTerm string `json:"search_term" jsonschema:"search term in simplified Chinese 简单中文"`
}

type SearchResultsOutput struct {
	Results []database.FlashCardWithSentences `json:"results"`
}

func (s *FlashcardService) SearchFlashCardsByEnglishDefinition(ctx context.Context, req *mcp.CallToolRequest, input SearchInputEnglish) (
	*mcp.CallToolResult, SearchResultsOutput, error,
) {
	cards, err := s.db.SearchEnglish(input.SearchTerm)

	if err != nil {
		return nil, SearchResultsOutput{}, err
	}

	return nil, SearchResultsOutput{Results: cards}, nil
}

func (s *FlashcardService) SearchFlashCardsByChinese(ctx context.Context, req *mcp.CallToolRequest, input SearchInputEnglish) (
	*mcp.CallToolResult, SearchResultsOutput, error,
) {
	cards, err := s.db.SearchChinese(input.SearchTerm)

	if err != nil {
		return nil, SearchResultsOutput{}, err
	}

	return nil, SearchResultsOutput{Results: cards}, nil
}

// Collections
type CollectionsOutput struct {
	Collections []database.PublicCollection `json:"collections"`
}

type CollectionInput struct {
	ID string `json:"id"`
}

type CollectionOutput struct {
	Collection database.PublicCollectionWithFlashcards `json:"collection"`
}

type NewCollectionInput struct {
	Name string `json:"name"`
}

type NewCollectionOutput struct {
	ID string `json:"ID"`
}

type MessageOutput struct {
	Message string `json:"message"`
}

type CardsInput struct {
	ID           string   `json:"id" jsonschema:"ID of the flashcard collection"`
	FlashcardIds []string `json:"flashcard_ids" jsonschema:"An array of strings containing the IDs of the flashcards to be added"`
}

func (s *FlashcardService) GetCollections(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
	*mcp.CallToolResult, CollectionsOutput, error,
) {

	collections, err := s.db.GetCollections()

	if err != nil {
		return nil, CollectionsOutput{}, err
	}

	return nil, CollectionsOutput{Collections: collections}, nil
}

func (s *FlashcardService) GetCollectionById(ctx context.Context, req *mcp.CallToolRequest, input CollectionInput) (
	*mcp.CallToolResult, CollectionOutput, error,
) {

	collection, err := s.db.GetCollection(input.ID)

	if err != nil {
		return nil, CollectionOutput{}, err
	}

	return nil, CollectionOutput{Collection: collection}, nil
}

func (s *FlashcardService) CreateCollection(ctx context.Context, req *mcp.CallToolRequest, input NewCollectionInput) (
	*mcp.CallToolResult, NewCollectionOutput, error) {
	id, err := s.db.CreateCollection(input.Name)

	if err != nil {
		return nil, NewCollectionOutput{}, err
	}

	return nil, NewCollectionOutput{ID: id}, nil
}

func (s *FlashcardService) DeleteCollection(ctx context.Context, req *mcp.CallToolRequest, input CollectionInput) (
	*mcp.CallToolResult, MessageOutput, error) {
	err := s.db.DeleteCollection(input.ID)

	if err != nil {
		return nil, MessageOutput{}, err
	}

	return nil, MessageOutput{Message: "Collection deleted"}, nil
}

func (s *FlashcardService) AddCardsToCollection(ctx context.Context, req *mcp.CallToolRequest, input CardsInput) (
	*mcp.CallToolResult, MessageOutput, error) {
	err := s.db.AddCardsToCollection(input.ID, input.FlashcardIds)

	if err != nil {
		return nil, MessageOutput{}, err
	}

	return nil, MessageOutput{Message: "Cards added to collection"}, nil
}

func (s *FlashcardService) RemoveCardsFromCollection(ctx context.Context, req *mcp.CallToolRequest, input CardsInput) (
	*mcp.CallToolResult, MessageOutput, error) {
	err := s.db.RemoveCardsFromCollection(input.ID, input.FlashcardIds)

	if err != nil {
		return nil, MessageOutput{}, err
	}

	return nil, MessageOutput{Message: "Cards removed from collection"}, nil
}

// * Attempts
type AttemptInput struct {
	ID      string `json:"id" jsonschema:"The ID of the attempted flashcard"`
	Correct bool   `json:"correct" jsonschema:"Whether the attempt was correct was right or not"`
}

type AttemptsOutput struct {
	ScoreCard database.ScoreCard `json:"scorecard"`
}

func (s *FlashcardService) GetAttempts(ctx context.Context, req *mcp.CallToolRequest, input FlashcardIdInput) (
	*mcp.CallToolResult, AttemptsOutput, error) {

	scorecard, err := s.db.GetAttempts(input.ID)

	if err != nil {
		return nil, AttemptsOutput{}, err
	}

	return nil, AttemptsOutput{ScoreCard: scorecard}, nil
}

func (s *FlashcardService) Mark(ctx context.Context, req *mcp.CallToolRequest, input AttemptInput) (
	*mcp.CallToolResult, MessageOutput, error) {
	err := s.db.MarkCard(input.ID, input.Correct)

	if err != nil {
		return nil, MessageOutput{}, err
	}

	return nil, MessageOutput{Message: "Card marked"}, nil

}
