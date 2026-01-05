package database

import (
	"math/rand/v2"
	"time"
)

type FlashcardSentence struct {
	Chinese string `json:"chinese"`
	English string `json:"english"`
}

type FlashCardWithSentences struct {
	ID        string              `json:"id"`
	Chinese   string              `json:"chinese"`
	Pinyin    string              `json:"pinyin"`
	English   string              `json:"english"`
	Sentences []FlashcardSentence `json:"sentences"`
}

type PublicCollectionWithFlashcards struct {
	ID         string                   `json:"id"`
	Name       string                   `json:"name"`
	CreatedAt  time.Time                `json:"createdAt"`
	Flashcards []FlashCardWithSentences `json:"flashcards"`
}

func clean_flashcard(card Flashcard) FlashCardWithSentences {

	flashcard_cleaned := FlashCardWithSentences{
		ID:        card.ID,
		Chinese:   card.Chinese,
		Pinyin:    card.Pinyin,
		English:   card.English,
		Sentences: []FlashcardSentence{},
	}

	for _, v := range card.Sentences {
		flashcard_cleaned.Sentences = append(flashcard_cleaned.Sentences, FlashcardSentence{
			Chinese: v.Chinese,
			English: v.English,
		})
	}

	return flashcard_cleaned
}

func (store *FlashCardStore) GetFlashCardById(id string) (FlashCardWithSentences, error) {
	var card = Flashcard{}

	tx := store.db.Table("flashcards").Preload("Sentences").Where("ID = ?", id)

	if err := tx.Take(&card).Error; err != nil {
		return FlashCardWithSentences{}, err
	}

	return clean_flashcard(card), nil
}

func (store *FlashCardStore) GetRandomFlashCard() (FlashCardWithSentences, error) {
	var card = Flashcard{}

	tx := store.db.Table("flashcards").Preload("Sentences").Order("RANDOM()")

	if err := tx.Take(&card).Error; err != nil {
		return FlashCardWithSentences{}, err
	}

	return clean_flashcard(card), nil
}

func (store *FlashCardStore) GetRandomFlashCardFromCollection(collection_id string) (FlashCardWithSentences, error) {
	collection := Collection{}

	if err := store.db.Table("collections").Where("id = ?", collection_id).Preload("Flashcards").Preload("Flashcards.Sentences").Take(&collection).Error; err != nil {
		return FlashCardWithSentences{}, err
	}

	card := collection.Flashcards[rand.IntN(len(collection.Flashcards))]

	return clean_flashcard(card), nil

}

// * Searching
func (store *FlashCardStore) SearchEnglish(seach_term string) ([]FlashCardWithSentences, error) {
	var cards []Flashcard

	err := store.db.Table("flashcards").Where("english LIKE ?", seach_term+"%").Preload("Sentences").Find(&cards).Error

	if err != nil {
		return []FlashCardWithSentences{}, err
	}

	search_results := make([]FlashCardWithSentences, len(cards))

	for i, card := range cards {
		search_results[i] = clean_flashcard(card)
	}

	return search_results, nil
}

func (store *FlashCardStore) SearchChinese(seach_term string) ([]FlashCardWithSentences, error) {
	var cards []Flashcard

	err := store.db.Table("flashcards").Where("chinese LIKE ?", seach_term+"%").Preload("Sentences").Find(&cards).Error

	if err != nil {
		return []FlashCardWithSentences{}, err
	}

	search_results := make([]FlashCardWithSentences, len(cards))

	for i, card := range cards {
		search_results[i] = clean_flashcard(card)
	}

	return search_results, nil
}

// * Attempts
type ScoreCard struct {
	Chinese  string
	Attempts int64
	Correct  float32
}

func (store *FlashCardStore) GetAttempts(id string) (ScoreCard, error) {
	scorecard := ScoreCard{}

	rows, err := store.db.Model(&Flashcard{}).Where("flashcards.id = ?", id).Joins("inner join answers on answers.flash_card_id = flashcards.id").Select("flashcards.chinese, answers.correct").Rows()

	if err != nil {
		return scorecard, err
	}

	defer rows.Close()

	for rows.Next() {
		var correct bool
		var chinese string
		err = rows.Scan(&chinese, &correct)

		if err != nil {
			return scorecard, err
		}

		scorecard.Chinese = chinese
		scorecard.Attempts += 1

		if correct {
			scorecard.Correct += 1
		}
	}

	if scorecard.Attempts > 0 {
		scorecard.Correct = (scorecard.Correct / float32(scorecard.Attempts)) * 100
	}

	return scorecard, nil
}

// * Collections
type PublicCollection struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"createdAt"`
	Flashcards int       `json:"num_flashcards"`
}

func (store *FlashCardStore) GetCollections() ([]PublicCollection, error) {
	collections := []Collection{}

	err := store.db.Table("collections").Where("deleted_at is NULL").Preload("Flashcards").Find(&collections).Order("createdAt DESC").Error

	if err != nil {
		return []PublicCollection{}, err
	}

	var public_collections = []PublicCollection{}

	for _, v := range collections {
		public_collections = append(public_collections, PublicCollection{
			ID:         v.ID,
			Name:       v.Name,
			CreatedAt:  v.CreatedAt,
			Flashcards: len(v.Flashcards),
		})
	}

	return public_collections, nil
}

func (store *FlashCardStore) GetCollection(id string) (PublicCollectionWithFlashcards, error) {
	collection := Collection{}

	err := store.db.Table("collections").Where("id = ?", id).Preload("Flashcards").Preload("Flashcards.Sentences").Take(&collection).Error

	if err != nil {
		return PublicCollectionWithFlashcards{}, err
	}

	public_collection := PublicCollectionWithFlashcards{}

	public_collection.ID = collection.ID
	public_collection.Name = collection.Name
	public_collection.CreatedAt = collection.CreatedAt
	public_collection.Flashcards = make([]FlashCardWithSentences, len(collection.Flashcards))

	for i, v := range collection.Flashcards {
		public_collection.Flashcards[i] = clean_flashcard(v)
	}

	return public_collection, nil
}
