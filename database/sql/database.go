package database

import (
	"log"

	"github.com/buixuankhai1204/-kSynerX-Change-Data-Management-Service/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Configuration() *gorm.DB {
	dsn := "host=localhost user=app dbname=mydb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database")
	}

	if err != nil {
		log.Fatal(err)
	}

	db.AutoMigrate(&model.Product{})

	return db
}
