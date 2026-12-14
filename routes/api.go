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
		api.GET("/status", handlers.Status)
		api.GET("/system", handlers.System)
		api.GET("/containers", handlers.Containers)
	}
}