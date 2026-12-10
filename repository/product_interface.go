package repository

import "kSynerX-Change-Data-Management-Service/model"

type ProductRepositoryInterface interface {
	InsertProduct(model.PostProduct) bool
	GetAllProduct() []model.Product
	GetOneProduct(uint) model.Product
	UpdateProduct(uint, model.PostProduct) model.Product
	DeleteProduct(uint) bool
}
