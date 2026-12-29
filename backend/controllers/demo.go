package controllers

import (
	"net/http"

	"gympass/backend/config"
	"gympass/backend/database"
	"gympass/backend/models"
	"gympass/backend/repository"
	"gympass/backend/utils"

	"github.com/gin-gonic/gin"
)

// demoOnly hides the demo sign-in unless the server runs as a public demo.
func demoOnly(c *gin.Context) bool {
	if !config.AppConfig.DemoMode {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return false
	}
	return true
}

// DemoMemberLogin signs the visitor in as the shared demo member.
func DemoMemberLogin(c *gin.Context) {
	if !demoOnly(c) {
		return
	}

	var user models.User
	if err := database.DB.Where("phone = ?", database.DemoMemberPhone).First(&user).Error; err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "The demo member is not set up"})
		return
	}
	token, err := utils.GenerateToken(int(user.ID), "user", "", user.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate User token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "role": "user", "is_onboarded": true, "user": user})
}

// DemoOwnerLogin signs the visitor in as the shared demo owner.
func DemoOwnerLogin(c *gin.Context) {
	if !demoOnly(c) {
		return
	}

	owner, err := repository.GetOwnerByEmail(database.DemoOwnerEmail)
	if err != nil || owner == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "The demo owner is not set up"})
		return
	}
	token, err := utils.GenerateToken(int(owner.ID), "owner", owner.Email, owner.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create authentication session"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "owner": owner})
}
