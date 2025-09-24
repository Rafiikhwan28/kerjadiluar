package main

import (
	"log"
	"os"

	"kerjadiluar/api-gateway/middleware"
	"kerjadiluar/api-gateway/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// middleware global (contoh logging & CORS)
	r.Use(middleware.CORSMiddleware())

	// routing
	routes.RegisterRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("API Gateway running on port", port)
	r.Run(":" + port)
}
