package zakat

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
	"zakatchain/blockchain"
	"zakatchain/crypto"
	"zakatchain/models"

	"github.com/robfig/cron/v3"
)

var scheduler *cron.Cron

// StartZakatScheduler starts the automated zakat deduction scheduler
func StartZakatScheduler() {
	scheduler = cron.New(cron.WithLocation(time.UTC))
	
	// Run every day at 00:00 UTC
	// For testing, you can change this to run every minute: "* * * * *"
	_, err := scheduler.AddFunc("0 0 * * *", ProcessDailyZakat)
	if err != nil {
		log.Printf("Failed to schedule zakat processor: %v", err)
		return
	}
	
	scheduler.Start()
	log.Println("✅ Zakat scheduler started successfully")
	
	// Optionally run once on startup for testing
	// go ProcessDailyZakat()
}

// StopZakatScheduler stops the scheduler
func StopZakatScheduler() {
	if scheduler != nil {
		scheduler.Stop()
		log.Println("Zakat scheduler stopped")
	}
}

// ProcessDailyZakat processes zakat deductions for all eligible users
func ProcessDailyZakat() {
	log.Println("🕌 Starting daily zakat processing...")
	
	startTime := time.Now()
	
	// Get zakat configuration
	zakatRate := 0.025 // 2.5%
	if rate := os.Getenv("ZAKAT_RATE"); rate != "" {
		if parsed, err := strconv.ParseFloat(rate, 64); err == nil {
			zakatRate = parsed
		}
	}
	
	threshold := uint64(1000000) // 1,000,000 satoshis minimum
	if t := os.Getenv("ZAKAT_THRESHOLD"); t != "" {
		if parsed, err := strconv.ParseUint(t, 10, 64); err == nil {
			threshold = parsed
		}
	}
	
	// Get all users with zakat enabled
	var users []models.User
	if err := models.DB.Where("zakat_enabled = ?", true).Find(&users).Error; err != nil {
		log.Printf("❌ Failed to fetch users for zakat: %v", err)
		return
	}
	
	log.Printf("Found %d users with zakat enabled", len(users))
	
	processed := 0
	totalDeducted := uint64(0)
	errors := 0
	
	for _, user := range users {
		// Check if user should be processed today
		// Only process if it's been at least 30 days since last zakat
		if !user.LastZakatDate.IsZero() && time.Since(user.LastZakatDate) < 30*24*time.Hour {
			continue
		}
		
		// Get wallet balance
		balance, err := blockchain.CalculateWalletBalance(user.WalletID)
		if err != nil {
			log.Printf("❌ Failed to get balance for user %s: %v", user.Email, err)
			errors++
			continue
		}
		
		// Check if balance meets threshold
		if balance < threshold {
			log.Printf("⏭️  Skipping user %s - balance %d below threshold %d", 
				user.Email, balance, threshold)
			continue
		}
		
		// Calculate zakat amount (2.5%)
		zakatAmount := uint64(float64(balance) * zakatRate)
		if zakatAmount == 0 {
			continue
		}
		
		// Process zakat deduction
		if err := ProcessUserZakat(&user, balance, zakatAmount); err != nil {
			log.Printf("❌ Failed to process zakat for user %s: %v", user.Email, err)
			errors++
			
			// Log the error
			models.CreateSystemLog(&user.ID, "ZAKAT_FAILED", 
				fmt.Sprintf("Failed to deduct zakat: %v", err), "", false)
			continue
		}
		
		processed++
		totalDeducted += zakatAmount
		
		log.Printf("✅ Processed zakat for user %s: %d satoshis (balance: %d)", 
			user.Email, zakatAmount, balance)
	}
	
	duration := time.Since(startTime)
	
	log.Printf("🕌 Zakat processing completed in %v", duration)
	log.Printf("📊 Processed: %d users, Total deducted: %d satoshis, Errors: %d", 
		processed, totalDeducted, errors)
	
	// Log summary
	models.CreateSystemLog(nil, "ZAKAT_BATCH_COMPLETE", 
		fmt.Sprintf("Processed %d users, deducted %d satoshis in %v", 
			processed, totalDeducted, duration), 
		"", true)
}

// ProcessUserZakat processes zakat deduction for a single user
func ProcessUserZakat(user *models.User, balance, zakatAmount uint64) error {
	// Get user's UTXOs
	selectedInputs, totalSelected, err := blockchain.SelectUTXOsForAmount(user.WalletID, zakatAmount)
	if err != nil {
		return fmt.Errorf("failed to select UTXOs: %w", err)
	}
	
	// Calculate change
	var changeOutput *blockchain.UTXOOutput
	if totalSelected > zakatAmount {
		changeOutput = &blockchain.UTXOOutput{
			WalletID: user.WalletID,
			Amount:   totalSelected - zakatAmount,
		}
	}
	
	// Decrypt user's private key
	// In production, you'd need the user's password for this
	// For automated zakat, we'll use a system password stored securely
	systemPassword := os.Getenv("SYSTEM_ENCRYPTION_PASSWORD")
	if systemPassword == "" {
		systemPassword = "default-system-password-change-this"
	}
	
	privateKeyHex, err := crypto.DecryptPrivateKey(user.EncryptedPrivateKey, systemPassword)
	if err != nil {
		return fmt.Errorf("failed to decrypt private key: %w", err)
	}
	
	// Create zakat transaction
	tx, err := blockchain.CreateZakatTransaction(
		user.WalletID,
		zakatAmount,
		privateKeyHex,
		selectedInputs,
		changeOutput,
	)
	if err != nil {
		return fmt.Errorf("failed to create zakat transaction: %w", err)
	}
	
	// Add transaction to blockchain
	bc := blockchain.GetBlockchain()
	if err := bc.AddTransaction(*tx); err != nil {
		return fmt.Errorf("failed to add transaction to blockchain: %w", err)
	}
	
	// Record zakat in database
	zakatRecord := models.ZakatRecord{
		UserID:        user.ID,
		WalletID:      user.WalletID,
		Amount:        zakatAmount,
		BalanceBefore: balance,
		TransactionID: tx.TxID,
	}
	
	if err := models.DB.Create(&zakatRecord).Error; err != nil {
		return fmt.Errorf("failed to create zakat record: %w", err)
	}
	
	// Update user's last zakat date
	user.LastZakatDate = time.Now().UTC()
	if err := models.DB.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	// Log the event
	details, _ := json.Marshal(map[string]interface{}{
		"amount":         zakatAmount,
		"balance_before": balance,
		"balance_after":  balance - zakatAmount,
		"transaction_id": tx.TxID,
	})
	
	models.CreateSystemLog(&user.ID, "ZAKAT_DEDUCTED", string(details), "", true)
	
	return nil
}

// GetUserZakatHistory returns zakat history for a user
func GetUserZakatHistory(userID uint) ([]models.ZakatRecord, error) {
	var records []models.ZakatRecord
	err := models.DB.Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&records).Error
	return records, err
}

// GetZakatStats returns zakat statistics
func GetZakatStats() (map[string]interface{}, error) {
	var totalZakat uint64
	models.DB.Model(&models.ZakatRecord{}).Select("COALESCE(SUM(amount), 0)").Scan(&totalZakat)
	
	var totalRecords int64
	models.DB.Model(&models.ZakatRecord{}).Count(&totalRecords)
	
	var uniqueUsers int64
	models.DB.Model(&models.ZakatRecord{}).Distinct("user_id").Count(&uniqueUsers)
	
	// Get zakat pool balance
	zakatPoolWallet := os.Getenv("ZAKAT_POOL_WALLET_ID")
	if zakatPoolWallet == "" {
		zakatPoolWallet = "ZAKAT_POOL_0000000000000000000000000000000000000000000000000000000000000000"
	}
	
	poolBalance, _ := blockchain.CalculateWalletBalance(zakatPoolWallet)
	
	return map[string]interface{}{
		"total_zakat_collected": totalZakat,
		"total_deductions":      totalRecords,
		"unique_contributors":   uniqueUsers,
		"pool_balance":          poolBalance,
	}, nil
}
