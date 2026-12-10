package repository

import (
	"log"

	"kSynerX-Change-Data-Management-Service/model"

	"gorm.io/gorm"
)

type ProductRepository struct {
	Db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepositoryInterface {
	return &ProductRepository{Db: db}
}

// DeleteProduct implements ProductRepositoryInterface
func (m *ProductRepository) DeleteProduct(id uint) bool {
	_, err := m.Db.Exec("DELETE FROM Product WHERE id = $1", id)
	if err != nil {
		log.Println(err)
		return false
	}
	return true
}

// GetAllProduct implements ProductRepositoryInterface
func (m *ProductRepository) GetAllProduct() []model.Product {
	query, err := m.Db.Query("SELECT * FROM Product")
	if err != nil {
		log.Println(err)
		return nil
	}
	var Products []model.Product
	if query != nil {
		for query.Next() {
			var (
				id       uint
				title    string
				genre    string
				volumes  uint8
				chapters uint16
				author   string
			)
			err := query.Scan(&id, &title, &genre, &volumes, &chapters, &author)
			if err != nil {
				log.Println(err)
			}
			Product := model.Product{Id: id, Title: title, Genre: genre, Volumes: volumes, Chapters: chapters, Author: author}
			Products = append(Products, Product)
		}
	}
	return Products
}

// GetOneProduct implements ProductRepositoryInterface
func (m *ProductRepository) GetOneProduct(id uint) model.Product {
	query, err := m.Db.Query("SELECT * FROM Product WHERE id = $1", id)
	if err != nil {
		log.Println(err)
		return model.Product{}
	}
	var Product model.Product
	if query != nil {
		for query.Next() {
			var (
				id       uint
				title    string
				genre    string
				volumes  uint8
				chapters uint16
				author   string
			)
			err := query.Scan(&id, &title, &genre, &volumes, &chapters, &author)
			if err != nil {
				log.Println(err)
			}
			Product = model.Product{Id: id, Title: title, Genre: genre, Volumes: volumes, Chapters: chapters, Author: author}
		}
	}
	return Product
}

// InsertProduct implements ProductRepositoryInterface
func (m *ProductRepository) InsertProduct(post model.PostProduct) bool {
	stmt, err := m.Db.Prepare("INSERT INTO Product(title, genre, volumes, chapters, author) VALUES ($1,$2,$3,$4,$5)")
	if err != nil {
		log.Println(err)
		return false
	}
	defer stmt.Close()

	_, err2 := stmt.Exec(post.Title, post.Genre, post.Volumes, post.Chapters, post.Author)
	if err2 != nil {
		log.Println(err2)
		return false
	}
	return true
}

// UpdateProduct implements ProductRepositoryInterface
func (m *ProductRepository) UpdateProduct(id uint, post model.PostProduct) model.Product {
	_, err := m.Db.Exec("UPDATE Product SET title = $1, genre = $2, volumes = $3, chapters = $4, author = $5 WHERE id = $6", post.Title, post.Genre, post.Volumes, post.Chapters, post.Author, id)
	if err != nil {
		log.Println(err)
		return model.Product{}
	}
	return m.GetOneProduct(id)
}
