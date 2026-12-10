package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"kSynerX-Change-Data-Management-Service/model"

	"github.com/go-faker/faker/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func SeedProducts(ctx context.Context, db *gorm.DB, count int, batchSize int) error {
	products := make([]model.Product, 0, count)

	for i := 0; i < count; i++ {
		var p model.Product
		if err := faker.FakeData(&p); err != nil {
			return fmt.Errorf("generate fake product %d: %w", i, err)
		}
		products = append(products, p)
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses().CreateInBatches(&products, batchSize)

		return res.Error
	})
}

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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	SeedProducts(ctx, db, 10, 10)

	return db
}
