package main

import (
	"wx_project/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建Gin引擎实例
	r := gin.Default()

	// 注册路由
	routes.RegisterRoutes(r)

	// 启动服务器，默认监听8080端口
	_ = r.Run()
}
