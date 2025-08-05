package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler for GET request retrieving the User
func (app *App) getUser(c *gin.Context) {
	id := c.Param("id")
	var user User

	if err := app.DB.First(&user, "external_id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Handler for POST request creating new User
func (app *App) postUser(c *gin.Context) {
	var user User

	if err := c.ShouldBindBodyWithJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if user.ExternalID == "" || user.Name == "" || user.Email == "" || user.DateOfBirth.IsZero() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
		return
	}

	if err := app.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
		return
	}

	c.JSON(http.StatusCreated, user)
}
