package controllers

import (
	"context"
	"net/http"

	"github.com/YoftaheAbraham/fiber-rest-api/db"
	"github.com/gin-gonic/gin"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func GetAllUsers(ctx *gin.Context) {
	rows, err := db.Conn.Query(context.Background(), `SELECT Id, Name, email FROM public.users ORDER BY id ASC`)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		users = append(users, u)
	}

	ctx.JSON(http.StatusOK, users)
}
