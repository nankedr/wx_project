package routes

import (
	"fmt"
	"io"
	"strings"
	"time"
	"wx_project/controllers"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册所有路由
func RegisterRoutes(r *gin.Engine) {

	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {

		var bodyStr string

		// 打印请求体（注意：读取后需要恢复数据）
		if param.Request.Body != nil {
			bodyBytes, err := io.ReadAll(param.Request.Body)
			if err == nil {
				// 仅打印前1024字节，避免大请求体
				bodyStr = string(bodyBytes)
				param.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))
			}
		}

		// 你的自定义格式
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\" body:%s\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
			bodyStr,
		)
	}))
	r.Use(gin.Recovery())

	// 首页路由
	r.GET("/", controllers.HomeHandler)

	// API路由组
	api := r.Group("/wx")
	{
		api.GET("/", controllers.VerifyHandler)
	}
}
