package main

import (
	"log"

	"go-auth/internal/config"
	"go-auth/internal/handler"
	"go-auth/internal/repository"
	"go-auth/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if err := config.ConnectDB(); err != nil {
		log.Fatal("DB error:", err)
	}

	userRepo := repository.NewUserRepository(config.DB)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	r := gin.Default()
	r.POST("/login", authHandler.Login)
	r.POST("/regist", authHandler.Register)
		for _, route := range r.Routes() {
		log.Println(route.Method, route.Path)
	}

	r.Run(":8080")
}
