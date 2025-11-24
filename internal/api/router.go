package api

import (
	"EasyTeleop/internal/api/middleware"
	"EasyTeleop/internal/handler" // 修正为handler目录
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	r := gin.Default()

	// CORS配置保持不变
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "EasyTeleop service is running",
		})
	})

	publicGroup := r.Group("/api/public")
	{
		publicGroup.POST("/login", handler.Login) // 需要实现登录接口生成令牌
	}

	// 需鉴权的API路由
	apiGroup := r.Group("/api")
	apiGroup.Use(middleware.JWTAuthHTTP()) // 应用HTTP鉴权中间件
	{
		deviceHandler := handler.NewDeviceHandler()
		videoHandler := handler.NewVideoHandler()
		forwardHandler := handler.NewForwardHandler()

		deviceHandler.RegisterRoutes(apiGroup)
		videoHandler.RegisterRoutes(apiGroup)
		apiGroup.Any("/forward/*path", forwardHandler.ForwardToPython)
	}

	return r
}
