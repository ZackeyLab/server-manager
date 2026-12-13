package handlers

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service": os.Getenv("COMPOSE_PROJECT_NAME"),
		"status": "ok",
	})
}