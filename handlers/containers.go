package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ZackeyLab/server-manager/services"
)

// コンテナ一覧の取得
func Containers(c *gin.Context) {
	containers, err := services.GetContainers()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, containers)
}