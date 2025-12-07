package controllers

import (
	"net/http"
	"strconv"
	"time"
	"zakatchain/blockchain"
	"zakatchain/middleware"
	"zakatchain/models"
	"zakatchain/zakat"

	"github.com/gin-gonic/gin"
)

// GetDashboardStats returns dashboard statistics for the user
func GetDashboardStats(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	walletID, _ := middleware.GetWalletID(c)

	// Get balance
	balance, _ := blockchain.CalculateWalletBalance(walletID)

	// Get transaction counts
	var sentCount, receivedCount int64
	models.DB.Model(&models.Transaction{}).
		Where("sender_wallet_id = ? AND status = ?", walletID, "confirmed").
		Count(&sentCount)
	models.DB.Model(&models.Transaction{}).
		Where("receiver_wallet_id = ? AND status = ?", walletID, "confirmed").
		Count(&receivedCount)

	// Get total sent and received amounts
	var sentAmount, receivedAmount uint64
	var sentTxs, receivedTxs []models.Transaction
	models.DB.Where("sender_wallet_id = ? AND status = ?", walletID, "confirmed").Find(&sentTxs)
	models.DB.Where("receiver_wallet_id = ? AND status = ?", walletID, "confirmed").Find(&receivedTxs)

	for _, tx := range sentTxs {
		sentAmount += tx.Amount
	}
	for _, tx := range receivedTxs {
		receivedAmount += tx.Amount
	}

	// Get zakat stats
	zakatRecords, _ := zakat.GetUserZakatHistory(userID)
	var totalZakat uint64
	for _, record := range zakatRecords {
		totalZakat += record.Amount
	}

	c.JSON(http.StatusOK, gin.H{
		"balance":         balance,
		"sent_count":      sentCount,
		"received_count":  receivedCount,
		"sent_amount":     sentAmount,
		"received_amount": receivedAmount,
		"total_zakat":     totalZakat,
		"zakat_count":     len(zakatRecords),
	})
}

// GetMonthlyReport returns monthly transaction summary
func GetMonthlyReport(c *gin.Context) {
	walletID, _ := middleware.GetWalletID(c)

	// Get month parameter (default: current month)
	year := time.Now().Year()
	month := int(time.Now().Month())

	if y := c.Query("year"); y != "" {
		if parsed, err := strconv.Atoi(y); err == nil {
			year = parsed
		}
	}
	if m := c.Query("month"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil && parsed >= 1 && parsed <= 12 {
			month = parsed
		}
	}

	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	// Get transactions for the month
	var transactions []models.Transaction
	models.DB.Where(
		"(sender_wallet_id = ? OR receiver_wallet_id = ?) AND timestamp >= ? AND timestamp < ? AND status = ?",
		walletID, walletID, startDate, endDate, "confirmed",
	).Order("timestamp desc").Find(&transactions)

	var sentAmount, receivedAmount uint64
	var sentCount, receivedCount int

	for _, tx := range transactions {
		if tx.SenderWalletID == walletID {
			sentAmount += tx.Amount
			sentCount++
		}
		if tx.ReceiverWalletID == walletID {
			receivedAmount += tx.Amount
			receivedCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"year":            year,
		"month":           month,
		"sent_amount":     sentAmount,
		"sent_count":      sentCount,
		"received_amount": receivedAmount,
		"received_count":  receivedCount,
		"net_amount":      int64(receivedAmount) - int64(sentAmount),
		"transactions":    transactions,
	})
}

// GetZakatReport returns zakat payment history
func GetZakatReport(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	records, err := zakat.GetUserZakatHistory(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get zakat records"})
		return
	}

	var totalZakat uint64
	for _, record := range records {
		totalZakat += record.Amount
	}

	c.JSON(http.StatusOK, gin.H{
		"records":     records,
		"total_zakat": totalZakat,
		"count":       len(records),
	})
}

// GetYearlyReport returns yearly summary
func GetYearlyReport(c *gin.Context) {
	walletID, _ := middleware.GetWalletID(c)
	userID, _ := middleware.GetUserID(c)

	year := time.Now().Year()
	if y := c.Query("year"); y != "" {
		if parsed, err := strconv.Atoi(y); err == nil {
			year = parsed
		}
	}

	startDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(1, 0, 0)

	// Get all transactions for the year
	var transactions []models.Transaction
	models.DB.Where(
		"(sender_wallet_id = ? OR receiver_wallet_id = ?) AND timestamp >= ? AND timestamp < ? AND status = ?",
		walletID, walletID, startDate, endDate, "confirmed",
	).Find(&transactions)

	var sentAmount, receivedAmount uint64
	monthlyData := make(map[int]map[string]interface{})

	for i := 1; i <= 12; i++ {
		monthlyData[i] = map[string]interface{}{
			"sent":     uint64(0),
			"received": uint64(0),
		}
	}

	for _, tx := range transactions {
		month := int(tx.Timestamp.Month())
		if tx.SenderWalletID == walletID {
			sentAmount += tx.Amount
			monthlyData[month]["sent"] = monthlyData[month]["sent"].(uint64) + tx.Amount
		}
		if tx.ReceiverWalletID == walletID {
			receivedAmount += tx.Amount
			monthlyData[month]["received"] = monthlyData[month]["received"].(uint64) + tx.Amount
		}
	}

	// Get zakat for the year
	var zakatRecords []models.ZakatRecord
	models.DB.Where("user_id = ? AND created_at >= ? AND created_at < ?", 
		userID, startDate, endDate).Find(&zakatRecords)

	var totalZakat uint64
	for _, record := range zakatRecords {
		totalZakat += record.Amount
	}

	c.JSON(http.StatusOK, gin.H{
		"year":            year,
		"sent_amount":     sentAmount,
		"received_amount": receivedAmount,
		"total_zakat":     totalZakat,
		"net_amount":      int64(receivedAmount) - int64(sentAmount),
		"monthly_data":    monthlyData,
	})
}

// GetGlobalStats returns global blockchain statistics
func GetGlobalStats(c *gin.Context) {
	zakatStats, _ := zakat.GetZakatStats()

	var totalUsers int64
	models.DB.Model(&models.User{}).Count(&totalUsers)

	bc := blockchain.GetBlockchain()

	c.JSON(http.StatusOK, gin.H{
		"total_blocks":       len(bc.Blocks),
		"total_users":        totalUsers,
		"zakat_stats":        zakatStats,
		"pending_transactions": len(bc.PendingTransactions),
	})
}
