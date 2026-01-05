package database

func Migrate() error {
	db, err := connectToDatabase()

	err = db.AutoMigrate(&Collection{}, &Flashcard{}, &Answer{}, &Sentence{})

	return err
}
