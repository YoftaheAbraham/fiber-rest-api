package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Users struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func GetAllUsers(ctx *gin.Context) error {
	println("User route requested")

	user := []Users{
		{ID: "1", Name: "John Doe", Email: "john.doe@example.com", Password: "password"},
		{ID: "2", Name: "Jane Doe", Email: "jane.doe@example.com", Password: "password"},
	}

	ctx.JSON(http.StatusOK, user)
	return nil
}
