package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ZackeyLab/server-manager/routes"
)

func main() {
	router := gin.Default()

	routes.Register(router)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}