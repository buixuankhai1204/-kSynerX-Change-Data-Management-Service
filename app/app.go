package app

import (
	"kSynerX-Change-Data-Management-Service/controller"

	database "kSynerX-Change-Data-Management-Service/database/sql"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type App struct {
	DB     *gorm.DB
	Router *gin.Engine
}

func (a *App) CreateConnection() {
	db := database.Configuration()
	a.DB = db
}

func (a *App) Routes() {
	r := gin.Default()
	controller := controller.NewProductController(a.DB)
	r.POST("/Product", controller.InsertProduct)
	r.GET("/Product", controller.GetAllProduct)
	r.GET("/Product/:id", controller.GetOneProduct)
	r.PUT("/Product/:id", controller.UpdateProduct)
	a.Router = r
}

func (a *App) Run() {
	a.Router.Run(":8080")
}
