package database

import (
	"log"

	"kSynerX-Change-Data-Management-Service/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Configuration() *gorm.DB {
	dsn := "host=db user=postgres password=admin123 dbname=cdms port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database")
	}

	if err != nil {
		log.Fatal(err)
	}

	db.AutoMigrate(&model.Product{})
	db.AutoMigrate(&model.WebhookEvent{})

	return db
}
