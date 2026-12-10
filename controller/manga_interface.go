package controller

import "github.com/gin-gonic/gin"

type ProductControllerInterface interface {
	InsertProduct(*gin.Context)
	GetAllProduct(*gin.Context)
	GetOneProduct(*gin.Context)
	UpdateProduct(*gin.Context)
}
