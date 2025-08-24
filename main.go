package main

import (
	"flag"
	"io"
	"os"
	"wx_project/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建Gin引擎实例
	r := gin.Default()

	// 记录到文件 和 控制台
	f, _ := os.Create("app.log")
	gin.DefaultWriter = io.MultiWriter(f, os.Stdout)

	// 注册路由
	routes.RegisterRoutes(r)

	// 定义端口命令行参数，默认8080
	port := flag.String("port", "8080", "server port number")
	flag.Parse()

	// 启动服务器，默认监听8080端口
	_ = r.Run(":" + *port)
}
