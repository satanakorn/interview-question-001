package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"person-management.com/person-management/config"
	"person-management.com/person-management/controllers"
	_ "person-management.com/person-management/docs"
	"person-management.com/person-management/models"
	"person-management.com/person-management/repositories"
	"person-management.com/person-management/routes"
	"person-management.com/person-management/services"
)

func main() {
	_ = godotenv.Load()

	appConfig, err := config.LoadApp()
	if err != nil {
		log.Fatal("load config: ", err)
	}

	database, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal("connect database: ", err)
	}

	if err := database.AutoMigrate(&models.Person{}); err != nil {
		log.Fatal("migrate: ", err)
	}

	personRepository := repositories.NewPersonRepository(database)
	personService := services.NewPersonService(personRepository)
	personController := controllers.NewPersonController(personService)

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: appConfig.CorsOrigins,
		AllowMethods: appConfig.CorsMethods,
		AllowHeaders: appConfig.CorsHeaders,
	}))

	routes.Register(router, personController)

	log.Printf("Person Management API http://localhost:%s", appConfig.Port)
	log.Printf("Swagger http://localhost:%s/swagger/index.html", appConfig.Port)
	log.Fatal(router.Run(":" + appConfig.Port))
}
