package routes

import (
	"mymongoapp/controllers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.Engine, controller *controllers.UserController) {

	userGroup := router.Group("/users")

	{
		userGroup.POST("/", controller.CreateUser)
		userGroup.GET("/stats", controller.GetUserStats)
		userGroup.GET("/spending", controller.GetUserSpending)
	}
}
