package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ZackeyLab/server-manager/services"
)

func Memory(c *gin.Context) {
	memory, err := services.GetMemory()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, memory)
}

func CPU(c *gin.Context) {
	cpu, err := services.GetCPU()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, cpu)
}