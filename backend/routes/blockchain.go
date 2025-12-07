package routes

import (
	"zakatchain/controllers"
	"zakatchain/middleware"

	"github.com/gin-gonic/gin"
)

func SetupBlockchainRoutes(router *gin.Engine) {
	blockchain := router.Group("/api/blockchain")
	{
		// Public endpoints
		blockchain.GET("/blocks", controllers.GetBlocks)
		blockchain.GET("/blocks/latest", controllers.GetLatestBlock)
		blockchain.GET("/blocks/:id", controllers.GetBlock)
		blockchain.GET("/blocks/:id/transactions", controllers.GetBlockTransactions)
		blockchain.GET("/stats", controllers.GetBlockchainStats)
		blockchain.GET("/validate", controllers.ValidateBlockchain)
	}

	// Mining endpoint (requires auth)
	mining := router.Group("/api/mining")
	mining.Use(middleware.AuthMiddleware())
	{
		mining.POST("/mine", controllers.MineBlock)
	}
}
