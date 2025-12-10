package main

import (
	"context"
	"fmt"
	"log"
	"mymongoapp/config"
	"mymongoapp/controllers"
	"mymongoapp/repository"
	"mymongoapp/routes"
	"mymongoapp/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Database Connect karein
	client := config.ConnectDB()

	defer func() {
		if err := client.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()
	fmt.Println("Main file chal rahi hai, DB connected hai.")
	userCollection := config.GetCollection(client, "users")
	userRepo := repository.NewUserRepository(userCollection)
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)
	router := gin.Default()
	routes.UserRoutes(router, userController)

	fmt.Println("Server is running on port 8080...")
	err := router.Run(":8080")
	if err != nil {
		log.Fatal("Server start nahi ho saka: ", err)
	}
}
