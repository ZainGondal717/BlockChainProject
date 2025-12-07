package routes

import (
	"zakatchain/controllers"
	"zakatchain/middleware"

	"github.com/gin-gonic/gin"
)

func SetupReportRoutes(router *gin.Engine) {
	reports := router.Group("/api/reports")
	reports.Use(middleware.AuthMiddleware())
	{
		reports.GET("/dashboard", controllers.GetDashboardStats)
		reports.GET("/monthly", controllers.GetMonthlyReport)
		reports.GET("/yearly", controllers.GetYearlyReport)
		reports.GET("/zakat", controllers.GetZakatReport)
		reports.GET("/global", controllers.GetGlobalStats)
	}

	// Beneficiaries
	beneficiaries := router.Group("/api/beneficiaries")
	beneficiaries.Use(middleware.AuthMiddleware())
	{
		beneficiaries.GET("", controllers.GetBeneficiaries)
		beneficiaries.POST("", controllers.AddBeneficiary)
		beneficiaries.PUT("/:id", controllers.UpdateBeneficiary)
		beneficiaries.DELETE("/:id", controllers.DeleteBeneficiary)
	}
}
