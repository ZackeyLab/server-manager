package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ZackeyLab/server-manager/handlers"
	"github.com/ZackeyLab/server-manager/middleware"
)

func Register(router *gin.Engine) {
	router.GET("/health", handlers.Health)

	api := router.Group("/api")
	api.Use(middleware.Auth())

	{
		api.GET("/health", handlers.Health)
		api.GET("/memory", handlers.Memory)
		api.GET("/cpu", handlers.CPU)
		api.GET("/storage", handlers.Storage)
		api.GET("/containers", handlers.Containers)
	}
}