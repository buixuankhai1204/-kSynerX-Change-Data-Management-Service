package repository

import (
	"context"
	"kSynerX-Change-Data-Management-Service/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProductRepository struct {
	Db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepositoryInterface {
	return &ProductRepository{Db: db}
}

// CreateProduct inserts a new row using PostProduct and returns the created Product.
func (m *ProductRepository) CreateProduct(ctx context.Context, post model.PostProduct) (model.Product, error) {
	product := post.ToProduct()

	err := m.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Returning{}).Create(&product).Error; err != nil {
			return err // triggers rollback
		}
		return nil
	})

	return product, err
}

// GetProductByID fetches a single record.
func (m *ProductRepository) GetProductByID(ctx context.Context, id uint) (model.Product, error) {
	var product model.Product
	err := m.Db.WithContext(ctx).First(&product, id).Error
	return product, err
}

// ListProducts fetches all records.
func (m *ProductRepository) ListProducts(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	err := m.Db.WithContext(ctx).Find(&products).Error
	return products, err
}

// UpdateProduct updates an existing row with PostProduct and returns the updated Product.
func (m *ProductRepository) UpdateProduct(ctx context.Context, id uint, post model.PostProduct) (model.Product, error) {
	var product model.Product

	err := m.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&product).
			Clauses(clause.Returning{}).
			Where("id = ?", id).
			// Use .Select("*") if UpdateProduct is a full PUT replacement (allows 0, "", false).
			// Remove .Select("*") if UpdateProduct is a partial PATCH (ignores zero values).
			Select("*").
			Updates(post)

		if res.Error != nil {
			return res.Error // triggers rollback
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})

	return product, err
}

// DeleteProduct deletes a row by ID inside a transaction.
func (m *ProductRepository) DeleteProduct(ctx context.Context, id uint) error {
	return m.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ?", id).Delete(&model.Product{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
