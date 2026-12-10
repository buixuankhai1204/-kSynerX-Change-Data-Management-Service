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
func (m *ProductRepository) CreateProduct(post model.PostProduct) (model.Product, error) {
	product := post.ToProduct()

	err := m.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Returning{}).Create(&product).Error; err != nil {
			return err // triggers rollback
		}
		return nil
	})

	return product, err
}

// GetProductByID fetches a single record.
func (m *ProductRepository) GetProductByID(id uint) (model.Product, error) {
	var product model.Product
	err := m.Db.First(&product, id).Error
	return product, err
}

// ListProducts fetches all records.
func (m *ProductRepository) ListProducts(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	err := m.Db.Find(&products).Error
	return products, err
}

// UpdateProduct updates an existing row with PostProduct and returns the updated Product.
func (m *ProductRepository) UpdateProduct(id uint, post model.PostProduct) (model.Product, error) {
	var product model.Product

	err := m.Db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&product).
			Clauses(clause.Returning{}).
			Where("id = ?", id).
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
func (m *ProductRepository) DeleteProduct(id uint) error {
	return m.Db.Transaction(func(tx *gorm.DB) error {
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

func (m *ProductRepository) BulkCreateProductsIfNotExist(posts []model.PostProduct) ([]model.PostProduct, int64, error) {
	if len(posts) == 0 {
		return []model.PostProduct{}, 0, nil
	}

	products := make([]model.PostProduct, 0, len(posts))

	var insertedCount int64

	err := m.Db.Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "productID"}},
				DoNothing: true,
			},
			clause.Returning{},
		).CreateInBatches(&products, 500)

		if res.Error != nil {
			return res.Error // triggers rollback
		}

		insertedCount = res.RowsAffected
		return nil
	})

	if err != nil {
		return nil, 0, err
	}

	return products, insertedCount, nil
}
