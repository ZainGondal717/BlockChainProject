package routes

import (
	"zakatchain/controllers"
	"zakatchain/middleware"

	"github.com/gin-gonic/gin"
)

func SetupLogRoutes(router *gin.Engine) {
	logs := router.Group("/api/logs")
	logs.Use(middleware.AuthMiddleware())
	{
		logs.GET("", controllers.GetLogs)
		logs.GET("/all", controllers.GetAllLogs)
		logs.GET("/actions", controllers.GetLogActions)
		logs.GET("/stats", controllers.GetLogStats)
	}
}
