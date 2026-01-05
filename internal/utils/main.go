package utils

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Envelope map[string]interface{}

func WriteJson(w http.ResponseWriter, status int, data Envelope) error {
	js, err := json.MarshalIndent(data, "", "  ")

	if err != nil {
		return err
	}

	js = append(js, '\n')

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)

	return nil
}

func ReadIDParam(r *http.Request) (int64, error) {
	idParam := chi.URLParam(r, "id")

	if idParam == "" {
		return 0, errors.New("INVALID ID PARAM")
	}

	id, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil {
		return 0, errors.New("INVALID ID PARAM")
	}

	return id, nil
}

func ReadCardID(r *http.Request) (string, error) {
	id_param := r.URL.Query().Get("id")

	if id_param == "" {
		return "", errors.New("INVALID ID PARAM")
	}

	return id_param, nil
}

func ReadLanguage(r *http.Request) string {
	language := strings.ToLower(r.URL.Query().Get("language"))

	if language == "chinese" {
		return "chinese"
	}

	return "english"
}

func ReadSearchTerm(r *http.Request) (string, error) {
	search_term := r.URL.Query().Get("search")

	if search_term == "" {
		return "", errors.New("search is required")
	}

	return search_term, nil
}

func readCardCorrect(r *http.Request) (bool, error) {
	correct_param := r.URL.Query().Get("correct")

	if correct_param == "" {
		return false, errors.New("INVALID ID PARAM")
	}

	correct, err := strconv.ParseBool(correct_param)

	if err != nil {
		return false, errors.New("INVALID ID PARAM")
	}

	return correct, nil
}

func ReadCardAnswerParams(r *http.Request) (string, bool, error) {
	id, err := ReadCardID(r)

	if err != nil {
		return id, false, err
	}

	correct, err := readCardCorrect(r)

	if err != nil {
		return id, correct, err
	}

	return id, correct, nil
}
