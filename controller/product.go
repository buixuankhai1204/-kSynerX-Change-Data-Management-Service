package controller

import (
	"kSynerX-Change-Data-Management-Service/model"
	"kSynerX-Change-Data-Management-Service/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductController struct {
	Db *gorm.DB
}

func NewProductController(db *gorm.DB) ProductControllerInterface {
	return &ProductController{Db: db}
}

// GetAllProduct implements ProductControllerInterface
func (m *ProductController) GetAllProduct(c *gin.Context) {
	DB := m.Db
	repository := repository.NewProductRepository(DB)
	get := repository.GetAllProduct()
	if get != nil {
		c.JSON(200, gin.H{"status": "success", "data": get, "msg": "get Product successfully"})
		return
	} else {
		c.JSON(200, gin.H{"status": "success", "data": nil, "msg": "Product not found"})
		return
	}
}

// GetOneProduct implements ProductControllerInterface
func (m *ProductController) GetOneProduct(c *gin.Context) {
	DB := m.Db
	var uri model.ProductUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(400, gin.H{"status": "failed", "msg": err})
		return
	}
	repository := repository.NewProductRepository(DB)
	get := repository.GetOneProduct(uri.ID)
	if (get != model.Product{}) {
		c.JSON(200, gin.H{"status": "success", "data": get, "msg": "get Product successfully"})
		return
	} else {
		c.JSON(200, gin.H{"status": "success", "data": nil, "msg": "Product not found"})
		return
	}
}

// InsertProduct implements ProductControllerInterface
func (m *ProductController) InsertProduct(c *gin.Context) {
	DB := m.Db
	var post model.PostProduct
	if err := c.ShouldBind(&post); err != nil {
		c.JSON(400, gin.H{"status": "failed", "msg": err})
		return
	}
	repository := repository.NewProductRepository(DB)
	insert := repository.InsertProduct(post)
	if insert {
		c.JSON(200, gin.H{"status": "success", "msg": "insert Product successfully"})
		return
	} else {
		c.JSON(500, gin.H{"status": "failed", "msg": "insert Product failed"})
		return
	}
}

// UpdateProduct implements ProductControllerInterface
func (m *ProductController) UpdateProduct(c *gin.Context) {
	DB := m.Db
	var post model.PostProduct
	var uri model.ProductUri
	if err := c.ShouldBind(&post); err != nil {
		c.JSON(400, gin.H{"status": "failed", "msg": err})
		return
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(400, gin.H{"status": "failed", "msg": err})
		return
	}
	repository := repository.NewProductRepository(DB)
	update := repository.UpdateProduct(uri.ID, post)
	if (update != model.Product{}) {
		c.JSON(200, gin.H{"status": "success", "data": update, "msg": "update Product successfully"})
		return
	} else {
		c.JSON(500, gin.H{"status": "failed", "data": nil, "msg": "update Product failed"})
		return
	}
}
