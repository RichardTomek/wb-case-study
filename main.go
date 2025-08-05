package main

import (
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	db := InitializeDB()

	app := &App{DB: db}

	router := gin.Default()
	router.POST("/save", app.postUser)
	router.GET("/:id", app.getUser)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router.Run(":" + port)
}
