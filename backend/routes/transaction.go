package routes

import (
	"zakatchain/controllers"
	"zakatchain/middleware"

	"github.com/gin-gonic/gin"
)

func SetupTransactionRoutes(router *gin.Engine) {
	tx := router.Group("/api/transaction")
	tx.Use(middleware.AuthMiddleware())
	{
		tx.POST("/send", controllers.SendTransaction)
		tx.GET("/history", controllers.GetTransactionHistory)
		tx.GET("/pending", controllers.GetPendingTransactions)
		tx.GET("/estimate-fee", controllers.EstimateFee)
	}

	// Public transaction endpoints
	router.GET("/api/transaction/:tx_id", controllers.GetTransaction)
}
