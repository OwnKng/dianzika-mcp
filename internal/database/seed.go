package database

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/charmbracelet/log"
	"github.com/gocarina/gocsv"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type flashcard struct {
	ID       string `csv:"id"`
	HskLevel int    `csv:"hsk_level"`
	Chinese  string `csv:"chinese"`
	Pinyin   string `csv:"pinyin"`
	English  string `csv:"english"`
}

type sentence struct {
	ID          string `csv:"id"`
	Chinese     string `csv:"chinese"`
	English     string `csv:"english"`
	FlashCardId string `csv:"flash_card_id"`
}

func seedVocab(db *gorm.DB, path string) error {
	file, err := os.OpenFile(path, os.O_RDONLY, os.ModePerm)

	if err != nil {
		return err
	}
	defer file.Close()
	var flashcards []flashcard

	csvReader := csv.NewReader(file)
	err = gocsv.UnmarshalCSV(csvReader, &flashcards)

	if err != nil {
		return err
	}

	tx := db.CreateInBatches(flashcards, 100)

	return tx.Error
}

func seedSentences(db *gorm.DB, path string) error {
	file, err := os.OpenFile(path, os.O_RDONLY, os.ModePerm)

	if err != nil {
		return err
	}
	defer file.Close()

	var sentences []sentence

	csv_reader := csv.NewReader(file)
	err = gocsv.UnmarshalCSV(csv_reader, &sentences)

	if err != nil {
		return err
	}

	tx := db.CreateInBatches(sentences, 1000)

	return tx.Error
}

func seedHskcollections(db *gorm.DB, path string, level int) error {
	file, err := os.OpenFile(path, os.O_RDONLY, os.ModePerm)

	if err != nil {
		return err
	}
	defer file.Close()
	var flashcards []flashcard

	csvReader := csv.NewReader(file)
	err = gocsv.UnmarshalCSV(csvReader, &flashcards)

	if err != nil {
		return err
	}

	var flashcards_at_level []string

	for _, flashcard := range flashcards {
		if flashcard.HskLevel != level {
			continue
		}

		flashcards_at_level = append(flashcards_at_level, flashcard.ID)
	}

	collection := Collection{ID: uuid.NewString(), Name: fmt.Sprintf("HSK level %d", level)}

	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&collection).Error; err != nil {
			return err
		}

		var flashcardsToAdd []Flashcard

		if err := tx.Where("id IN ?", flashcards_at_level).Find(&flashcardsToAdd).Error; err != nil {
			return err
		}

		if err := tx.Model(&collection).Association("Flashcards").Append(flashcardsToAdd); err != nil {
			return err
		}

		return nil
	})

	return err
}

func SeedDatabase() error {
	db, err := connectToDatabase()

	if err != nil {
		return err
	}

	//_ Delete the existing data
	tx := db.Exec("DELETE FROM collections; DELETE FROM flashcards; DELETE FROM answers; DELETE FROM sentences; DELETE FROM collection_flashcards;")

	if tx.Error != nil {
		panic(tx.Error)
	}

	log.Info("Tables reset")

	//* Vocab
	err = seedVocab(db, "internal/database/data/vocab-with-ids.csv")

	if err != nil {
		return err
	}

	log.Info("Vocab seeded")

	//* Sentences
	err = seedSentences(db, "internal/database/data/sentences-with-ids.csv")

	if err != nil {
		return err
	}

	log.Info("Sentences seeded")

	//* Collections

	//_ Seed the hsk collections
	for i := 1; i <= 6; i++ {
		err = seedHskcollections(db, "internal/database/data/vocab-with-ids.csv", i)
		if err != nil {
			log.Warn(fmt.Sprintf("Unable to create collections for HSK level seeded %d", i))
		} else {
			log.Info(fmt.Sprintf("Seeded collection for HSK level %d", i))
		}

	}

	return err
}
