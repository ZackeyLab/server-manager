package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ZackeyLab/server-manager/services"
)

// システム構成情報の取得
func System(c *gin.Context) {
	system, err := services.GetSystem()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, system)
}