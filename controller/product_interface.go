package controller

import "github.com/gin-gonic/gin"

type ProductControllerInterface interface {
	InsertProduct(*gin.Context)
	GetProductById(*gin.Context)
	UpdateProduct(*gin.Context)
	DeleteProduct(*gin.Context)
	MultiFilesUpload(*gin.Context)
}
