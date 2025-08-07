package routes

import (
	"wx_project/controllers"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册所有路由
func RegisterRoutes(r *gin.Engine) {
	// 首页路由
	r.GET("/", controllers.HomeHandler)

	// API路由组
	api := r.Group("/wx")
	{
		api.GET("/", controllers.VerifyHandler)
	}
}
