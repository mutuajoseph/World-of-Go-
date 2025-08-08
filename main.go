package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func getPort() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

func main() {
	port := getPort()

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, Moringa! 👋",
			"tech":    "Go + Gin",
			"hint":    "Try GET /healthz",
		})
	})

	router.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	log.Printf("Server listening on http://localhost:%s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
