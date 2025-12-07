package routes

import (
	"zakatchain/controllers"
	"zakatchain/middleware"

	"github.com/gin-gonic/gin"
)

func SetupWalletRoutes(router *gin.Engine) {
	wallet := router.Group("/api/wallet")
	wallet.Use(middleware.AuthMiddleware())
	{
		wallet.GET("/info", controllers.GetWallet)
		wallet.GET("/balance", controllers.GetBalance)
		wallet.GET("/utxos", controllers.GetUTXOs)
		wallet.POST("/export-key", controllers.ExportPrivateKey)
		wallet.GET("/profile", controllers.GetProfile)
		wallet.PUT("/profile", controllers.UpdateProfile)
	}

	// Public wallet info (no auth required)
	router.GET("/api/wallet/:wallet_id/info", controllers.GetWalletInfo)

	// Wallet import (no auth required - creates new user)
	router.POST("/api/wallet/import", controllers.ImportPrivateKey)
}
