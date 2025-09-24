package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "Welcome to KerjaDiluar API Gateway"})
		})

		// Proxy ke auth-service
		api.Any("/auth/*path", proxy("http://localhost:8081"))

		// Proxy ke user-service
		api.Any("/users/*path", proxy("http://localhost:8082"))

		// Proxy ke job-service
		api.Any("/jobs/*path", proxy("http://localhost:8083"))
	}
}
