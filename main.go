package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ping(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

func main() {
	server := gin.Default()

	server.GET("/ping", ping)

	server.Run(":3000")
}
