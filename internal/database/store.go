package database

import "gorm.io/gorm"

type FlashCardStore struct {
	db *gorm.DB
}

func CreateStore() (FlashCardStore, error) {
	store := FlashCardStore{}

	db, err := connectToDatabase()

	if err != nil {
		return store, err
	}

	store.db = db

	return store, nil
}
