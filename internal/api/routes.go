package api

import (
	"github.com/go-chi/chi/v5"
)

func CreateRoutes(app *ApiHandler) *chi.Mux {
	r := chi.NewRouter()

	//* Status
	r.Get("/status", app.Status)

	//* Flashcards
	r.Get("/flashcard", app.GetRandomCard)
	r.Get("/flashcard/{id}", app.GetCardById)
	r.Get("/flashcard/search", app.SearchVocab)
	r.Get("/mark", app.Mark)

	//* Attemps
	r.Get("/attempts", app.GetAttempts)

	//* Collections
	r.Get("/collections", app.GetCollections)

	r.Post("/collections/new", app.CreateCollection)
	r.Get("/collections/{id}", app.GetCollection)
	r.Delete("/collections/{id}", app.DeleteCollection)

	r.Post("/collections/{id}/add", app.AddCardsToCollection)
	r.Post("/collections/{id}/remove", app.RemoveCardsFromCollection)

	return r
}
