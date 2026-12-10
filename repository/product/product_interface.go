package repository

import (
	"kSynerX-Change-Data-Management-Service/model"
)

type ProductRepositoryInterface interface {
	CreateProduct(model.PostProduct) (model.Product, error)
	GetProductByID(uint) (model.Product, error)
	UpdateProduct(uint, model.PostProduct) (model.Product, error)
	DeleteProduct(uint) error
	BulkCreateProductsIfNotExist([]model.PostProduct) ([]model.PostProduct, int64, error)
}
