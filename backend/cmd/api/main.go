package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")
	{
		api.GET("/profile", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Profile endpoint",
			})
		})

		api.GET("/opportunities", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Catalog endpoint",
			})
		})

		api.GET("/recommendations", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Recommendations endpoint",
			})
		})

		api.GET("/favorites", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Favorites endpoint",
			})
		})
	}

	r.Run(":8080")
}
