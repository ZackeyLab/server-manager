package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ZackeyLab/server-manager/services"
)

// システム稼働情報の取得
func Status(c *gin.Context) {
	status, err := services.GetStatus()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, status)
}