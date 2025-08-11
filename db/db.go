package db

import (
	"inventory-book-api/models"
	"log"
	"os"

	_ "database/sql"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func InitDB() *gorm.DB {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error Load .env")
	}

	conn := os.Getenv("POSTGRES_URL")
	db, err := gorm.Open("postgres", conn)
	if err != nil {
		log.Fatal(err)
	}

	Migrate(db)

	return db
}

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&models.Book{})

	data := models.Book{}
	if db.Find(&data).RecordNotFound() {
		seederBook(db)
	}
	db.AutoMigrate(&models.Login{})
}

func seederBook(db *gorm.DB) {
	data := []models.Book{{
		Title: "Perjalanan Ini",
		Author: "Jojo",
		Description: "Buku Tentang Perjalanan",
		Stock: 10,
	}, {
		Title: "Pengobatan Herbal",
		Author: "Sindy",
		Description: "Buku Tentang Pengobatan",
		Stock: 5,
	}, {
		Title: "Seputar Hewan",
		Author: "Kiki",
		Description: "Buku Tentang Hewan",
		Stock: 7,
	}, {
		Title: "Berita Terkini",
		Author: "Sindy",
		Description: "Buku Tentang Berita",
		Stock: 5,
	}}

	for _, v := range data {
		db.Create(&v)
	}
}