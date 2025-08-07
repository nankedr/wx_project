package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HomeHandler 首页处理函数
func HomeHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello World",
		"status":  "success",
	})
}
