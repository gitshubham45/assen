package main

import (
	"assen/game"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/", func(ctx *gin.Context) {

		ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	r.POST("/submit" , game.Engine)

	r.Run(":8000")
}
