package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/YoftaheAbraham/fiber-rest-api/db"
	"github.com/YoftaheAbraham/fiber-rest-api/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error while loading .env")
	}
	db.InitDb()
	api := gin.Default()

	users := api.Group("/users")

	routes.RegisterUserRoutes(users)

	api.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, World!",
		})
	})

	api.Run(":8080")
	fmt.Println("API is running on port 8080")
}
