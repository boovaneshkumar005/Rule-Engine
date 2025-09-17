package main

import (
	"ruleengine/api"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/apply-discount", api.ApplyDiscountHandler)

	r.Run(":8080") // start server
}
