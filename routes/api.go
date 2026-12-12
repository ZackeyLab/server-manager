package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ZackeyLab/template-manager-go/handlers"
	"github.com/ZackeyLab/template-manager-go/middleware"
)

func Register(router *gin.Engine) {
	router.GET("/health", handlers.Health)

	api := router.Group("/api")
	api.Use(middleware.Auth())

	{
		api.GET("/health", handlers.Health)
	}
}