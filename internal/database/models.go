package database

import (
	"gorm.io/gorm"
)

type Collection struct {
	gorm.Model
	ID         string      `gorm:"primaryKey;type:uuid" json:"id"`
	Name       string      `json:"name"`
	Flashcards []Flashcard `gorm:"many2many:collection_flashcards" json:"flashcards"`
}

type Flashcard struct {
	gorm.Model
	ID        string      `gorm:"primaryKey;type:uuid"`
	HskLevel  int         `json:"hsk_level"`
	Chinese   string      `json:"chinese"`
	Pinyin    string      `json:"pinyin"`
	English   string      `json:"english"`
	Answers   []*Answer   `gorm:"foreignKey:FlashCardID"`
	Sentences []*Sentence `gorm:"foreignKey:FlashCardID"`
}

type Answer struct {
	gorm.Model
	ID          string `gorm:"primaryKey;type:uuid"`
	Correct     bool   `json:"correct"`
	FlashCardID string `json:"flash_card_id"`
}

type Sentence struct {
	gorm.Model
	ID          string `gorm:"primaryKey;type:uuid"`
	English     string `json:"english"`
	Chinese     string `json:"chinese"`
	FlashCardID string `json:"flash_card_id"`
}
