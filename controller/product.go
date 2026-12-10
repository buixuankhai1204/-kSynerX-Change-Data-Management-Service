package controller

import (
	"kSynerX-Change-Data-Management-Service/model"
	repository "kSynerX-Change-Data-Management-Service/repository/product"
	parser "kSynerX-Change-Data-Management-Service/ultil"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductController struct {
	Db *gorm.DB
}

func NewProductController(db *gorm.DB) ProductControllerInterface {
	return &ProductController{Db: db}
}

// GetOneProduct implements ProductControllerInterface
func (m *ProductController) GetProductById(c *gin.Context) {
	DB := m.Db
	var uri model.ProductUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(400, gin.H{"status": "failed", "msg": err})
		return
	}
	repository := repository.NewProductRepository(DB)
	get, err := repository.GetProductByID(uri.ID)
	if err != nil {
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
	_, err := repository.CreateProduct(post)
	if err != nil {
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
	update, err := repository.UpdateProduct(uri.ID, post)
	if err != nil {
		c.JSON(200, gin.H{"status": "success", "data": update, "msg": "update Product successfully"})
		return
	} else {
		c.JSON(500, gin.H{"status": "failed", "data": nil, "msg": "update Product failed"})
		return
	}
}

// DeleteProduct implements ProductControllerInterface
func (m *ProductController) DeleteProduct(c *gin.Context) {
	DB := m.Db
	var uri model.ProductUri

	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(400, gin.H{"status": "failed", "msg": err})
		return
	}
	repository := repository.NewProductRepository(DB)
	Delete := repository.DeleteProduct(uri.ID)
	if Delete != nil {
		c.JSON(200, gin.H{"status": "success", "data": Delete, "msg": "Delete Product successfully"})
		return
	} else {
		c.JSON(500, gin.H{"status": "failed", "data": nil, "msg": "Delete Product failed"})
		return
	}
}

func (m *ProductController) MultiFilesUpload(c *gin.Context) {
	DB := m.Db

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var results []model.PostProduct

	for _, fileHeader := range form.File["files"] {
		f, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		defer f.Close()

		items, err := parser.ParseSimpleCSV(f)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"file": fileHeader.Filename, "error": err.Error()})
			return
		}
		for _, item := range items {
			results = append(results, item.ToPostProduct())
		}

		repository := repository.NewProductRepository(DB)
		multiFileUpload, _, _ := repository.BulkCreateProductsIfNotExist(results)

		if multiFileUpload != nil {
			c.JSON(200, gin.H{"status": "success", "data": multiFileUpload, "msg": "Multi files upload successfully"})
			return
		} else {
			c.JSON(500, gin.H{"status": "failed", "data": nil, "msg": "Multi files upload failed"})
			return
		}
	}

}
