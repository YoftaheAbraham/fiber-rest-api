package routes

import (
	"fmt"

	"github.com/YoftaheAbraham/fiber-rest-api/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(api *gin.RouterGroup) {
	fmt.Println("Registering routes...")

	api.GET("/", func(ctx *gin.Context) {
		controllers.GetAllUsers(ctx)
	})

	api.POST("/register", func(ctx *gin.Context) {
		controllers.RegisterUser(ctx)
	})

	println("Routers are registered!")
}
