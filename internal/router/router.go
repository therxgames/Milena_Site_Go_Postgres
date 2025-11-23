package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"milena/internal/handlers"
	"milena/internal/middleware"
	"net/http"
)

func Init() {
	router := gin.Default()
	router.Use(cors.Default())

	// Auth
	router.POST("/api/register", handlers.Register)
	router.POST("/api/login", handlers.Login)
	router.GET("/api/profile", handlers.Profile)

	// Arts metadata
	router.GET("/api/arts/metadata", handlers.GetArtsMetadata)
	router.GET("/api/arts", handlers.GetArts)
	router.GET("/api/arts/:id", handlers.GetArtById)

	auth := router.Group("/api")

	auth.Use(middleware.AuthRequired())
	{
		auth.GET("/api/dashboard", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "dashboard",
			})
		})
	}

	router.Run(":8080")
}
