package routes

import (
	"person-management.com/person-management/controllers"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Register(router *gin.Engine, personController *controllers.PersonController) {
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api")
	api.GET("/persons", personController.GetAll)
	api.GET("/persons/:id", personController.GetByID)
	api.POST("/persons", personController.Create)
}
