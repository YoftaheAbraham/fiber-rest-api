package controllers

import (
	"context"
	"fmt"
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
	fmt.Println("Users handler...")
	rows, err := db.Conn.Query(context.Background(), `SELECT * FROM public.users`)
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
	fmt.Print(users)

	ctx.JSON(http.StatusOK, users)
}

func RegisterUser(ctx *gin.Context) {
	fmt.Println("Register hander updated")
	_, err := db.Conn.Exec(context.Background(),
		`INSERT INTO public.users (Name, email) VALUES ($1, $2)`,
		"Jordan", "jordan@gmail.com",
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}
