package controllers

import (
	"mymongoapp/models"
	"mymongoapp/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	Service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{
		Service: service,
	}
}
func (uc *UserController) CreateUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := uc.Service.CreateUser(&user); err != nil {
		c.JSON(500, gin.H{"error": "User creation failed"})
		return
	}
	c.JSON(201, gin.H{"message": "User created successfully"})
}
func (uc *UserController) GetUserStats(c *gin.Context) {
	stats, err := uc.Service.GetUserStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Stats fetch nahi ho sake"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}
func (uc *UserController) GetUserSpending(c *gin.Context) {
	stats, err := uc.Service.GetUserSpending()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "spends fetch nahi ho sake"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}
