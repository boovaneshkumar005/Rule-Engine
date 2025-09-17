package api

import (
	"fmt"
	"net/http"
	"ruleengine/engine"
	"ruleengine/models"

	"github.com/gin-gonic/gin"
)

func ApplyDiscountHandler(c *gin.Context) {
	var order models.Order

	if err := c.ShouldBindJSON(&order); err != nil {
		fmt.Println("Error binding JSON:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Apply rules
	if err := engine.ApplyRules(&order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, order)
}
