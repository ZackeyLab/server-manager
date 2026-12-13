package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v4/disk"
)

func Storage(c *gin.Context) {
	storage, err := disk.Usage("/host/storage")

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get storage information",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": storage.Total,
		"used":  storage.Used,
		"free":  storage.Free,
		"usage": storage.UsedPercent,
	})
}