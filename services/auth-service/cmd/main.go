package main

import (
	"log"

	"kerjadiluar/auth-service/internal/configs"
	"kerjadiluar/auth-service/internal/handler"
	"kerjadiluar/auth-service/internal/repository"
	"kerjadiluar/auth-service/internal/service"

	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, relying on env variables")
	}

	cfg := configs.NewConfigFromEnv()
	db := configs.ConnectDB(cfg) // returns *gorm.DB

	// run migrations for auth tables
	db.AutoMigrate(&repository.User{}, &repository.Role{}, &repository.Profile{})

	userRepo := repository.NewUserRepo(db)
	authSvc := service.NewAuthService(userRepo, cfg)
	authHandler := handler.NewAuthHandler(authSvc)

	r := gin.Default()
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", handler.JWTMiddleware(cfg.JWTSecret), authHandler.Me)
		}
	}

	port := cfg.Port
	r.Run(":" + port)
}
