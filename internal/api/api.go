package api

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/charmbracelet/log"
	"github.com/go-chi/chi/v5"
	"github.com/ownkng/dianzika/internal/database"
	"github.com/ownkng/dianzika/internal/utils"
)

type ApiHandler struct {
	store  database.FlashCardStore
	Logger *log.Logger
}

func NewApiHandler() (*ApiHandler, error) {
	logger := log.New(os.Stdout)

	store, err := database.CreateStore()

	if err != nil {
		return nil, err
	}

	app := &ApiHandler{
		store:  store,
		Logger: logger,
	}

	return app, nil
}

func (api_handler *ApiHandler) GetRandomCard(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id != "" {
		card, err := api_handler.store.GetRandomFlashCardFromCollection(id)

		if err != nil {
			api_handler.Logger.Error("ERROR: DB error %w", err)
			utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to retrive card"})
			return
		}

		utils.WriteJson(w, http.StatusOK, utils.Envelope{"card": card})
		return
	}

	card, err := api_handler.store.GetRandomFlashCard()

	if err != nil {
		api_handler.Logger.Error("ERROR: DB error %w", err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to retrive card"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"card": card})
}

func (api_handler *ApiHandler) GetCardById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	card, err := api_handler.store.GetFlashCardById(id)

	if err != nil {
		api_handler.Logger.Error("ERROR: DB error %w", err)
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Unable to retrive card"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"card": card})
}

func (api_handler *ApiHandler) GetAttempts(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ReadCardID(r)

	if err != nil {
		api_handler.Logger.Error("ERROR: Read ID Param %w", err)
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "invalid param id"})
		return
	}

	attempts, err := api_handler.store.GetAttempts(id)

	if err != nil {
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to retrive attempts"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"attempts": attempts})
}

func (api_handler *ApiHandler) SearchVocab(w http.ResponseWriter, r *http.Request) {
	search_term, err := utils.ReadSearchTerm(r)

	if err != nil {
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": err})
		return
	}

	language := utils.ReadLanguage(r)

	if language == "chinese" {
		search_results, err := api_handler.store.SearchChinese(search_term)

		if err != nil {
			api_handler.Logger.Error("Error searching results", err)
			utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to retrieve search results"})
			return
		}

		utils.WriteJson(w, http.StatusOK, utils.Envelope{"results": search_results})
		return
	}

	if language == "english" {
		search_results, err := api_handler.store.SearchEnglish(search_term)

		if err != nil {
			api_handler.Logger.Error("Error searching results", err)
			utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to retrieve search results"})
			return
		}

		utils.WriteJson(w, http.StatusOK, utils.Envelope{"results": search_results})
		return
	}
}

//Scorecards

func (api_handler *ApiHandler) Mark(w http.ResponseWriter, r *http.Request) {
	id, correct, err := utils.ReadCardAnswerParams(r)

	if err != nil {
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": err})
		return
	}

	err = api_handler.store.MarkCard(id, correct)

	if err != nil {
		api_handler.Logger.Error("ERROR: Read updating card")
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": err})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"id": id})
}

// _ Collections
func (api_handler *ApiHandler) GetCollections(w http.ResponseWriter, r *http.Request) {

	collections, err := api_handler.store.GetCollections()

	if err != nil {
		api_handler.Logger.Error("ERROR: %s", err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to retrieve collections"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"collections": collections})
}

type NewCollection struct {
	Name string `json:"name"`
}

func (api_handler *ApiHandler) CreateCollection(w http.ResponseWriter, r *http.Request) {
	new_collection := NewCollection{}

	err := json.NewDecoder(r.Body).Decode(&new_collection)

	if err != nil {
		api_handler.Logger.Error("ERROR: %s", err)
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Bad request"})
		return
	}

	id, err := api_handler.store.CreateCollection(new_collection.Name)

	if err != nil {
		api_handler.Logger.Error("ERROR: %s", err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to create collection"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"id": id})

}

func (api_handler *ApiHandler) GetCollection(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	collection, err := api_handler.store.GetCollection(id)

	if err != nil {
		api_handler.Logger.Error(err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to retrieve collection"})
		return
	}

	if collection.ID == "" {
		utils.WriteJson(w, http.StatusNotFound, utils.Envelope{"error": "Collection not found"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"collection": collection})
}

type UpdateCardsStruct struct {
	FlashCardIDs []string `json:"flashcard_ids"`
}

func (api_handler *ApiHandler) AddCardsToCollection(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	cards_to_be_added := UpdateCardsStruct{}

	err := json.NewDecoder(r.Body).Decode(&cards_to_be_added)

	if err != nil {
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Bad request"})
		return
	}

	err = api_handler.store.AddCardsToCollection(id, cards_to_be_added.FlashCardIDs)

	if err != nil {
		api_handler.Logger.Error(err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to add cards to collection"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"message": "Cards added to collection"})
}

func (api_handler *ApiHandler) RemoveCardsFromCollection(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	cards_to_be_removed := UpdateCardsStruct{}

	err := json.NewDecoder(r.Body).Decode(&cards_to_be_removed)

	if err != nil {
		utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Bad request"})
		return
	}

	err = api_handler.store.RemoveCardsFromCollection(id, cards_to_be_removed.FlashCardIDs)

	if err != nil {
		api_handler.Logger.Error(err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to remove cards from collection"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"message": "Cards removed from collection"})
}

func (api_handler *ApiHandler) DeleteCollection(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := api_handler.store.DeleteCollection(id)

	if err != nil {
		api_handler.Logger.Error(err)
		utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Unable to delete collection"})
		return
	}

	utils.WriteJson(w, http.StatusOK, utils.Envelope{"message": "Collection deleted"})
}

func (api_handler *ApiHandler) Status(w http.ResponseWriter, r *http.Request) {
	utils.WriteJson(w, http.StatusOK, utils.Envelope{"status": "Status is okay"})
}
