package database

import (
	"github.com/google/uuid"
)

func (store *FlashCardStore) markCorrect(id string) error {
	answer := Answer{
		FlashCardID: id,
		Correct:     true,
		ID:          uuid.New().String(),
	}

	tx := store.db.Create(&answer)

	if tx.Error != nil {
		return tx.Error
	}

	return nil
}

func (store *FlashCardStore) markIncorrect(id string) error {
	answer := Answer{
		FlashCardID: id,
		Correct:     false,
		ID:          uuid.New().String(),
	}

	tx := store.db.Create(&answer)

	if tx.Error != nil {
		return tx.Error
	}

	return nil
}

func (store *FlashCardStore) MarkCard(id string, correct bool) error {
	if correct {
		return store.markCorrect(id)
	}

	return store.markIncorrect(id)
}

func (store *FlashCardStore) CreateCollection(name string) (string, error) {
	collection := Collection{ID: uuid.NewString(), Name: name}

	err := store.db.Create(&collection).Error

	if err != nil {
		return "", err
	}

	return collection.ID, nil
}

func (store *FlashCardStore) DeleteCollection(id string) error {
	return store.db.Delete(&Collection{ID: id}).Error
}

func (store *FlashCardStore) AddCardsToCollection(id string, flashcard_ids []string) error {
	cards := make([]Flashcard, len(flashcard_ids))

	for i, v := range flashcard_ids {
		cards[i].ID = v
	}

	err := store.db.Model(&Collection{ID: id}).Association("Flashcards").Append(cards)

	return err
}

func (store *FlashCardStore) RemoveCardsFromCollection(id string, flashcard_ids []string) error {
	cards := make([]Flashcard, len(flashcard_ids))

	for i, v := range flashcard_ids {
		cards[i].ID = v
	}

	err := store.db.Model(&Collection{ID: id}).Association("Flashcards").Delete(&cards)

	return err
}

type NewFlashcardStuct struct {
	Chinese string `json:"chinese"`
	Pinyin  string `json:"pinyin"`
	English string `json:"english"`
}

func (store *FlashCardStore) CreateFlashcard(new_card NewFlashcardStuct) (string, error) {
	card := Flashcard{
		ID:      uuid.NewString(),
		Pinyin:  new_card.Pinyin,
		English: new_card.English,
		Chinese: new_card.Chinese,
	}

	err := store.db.Create(&card).Error
	if err != nil {
		return "", err
	}

	return card.ID, nil
}

func (store *FlashCardStore) DeleteFlashcard(id string) error {
	return store.db.Delete(&Flashcard{ID: id}).Error
}
