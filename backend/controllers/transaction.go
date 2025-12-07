package controllers

import (
	"fmt"
	"net/http"
	"zakatchain/blockchain"
	"zakatchain/crypto"
	"zakatchain/middleware"
	"zakatchain/models"

	"github.com/gin-gonic/gin"
)

type SendMoneyRequest struct {
	ReceiverWalletID string `json:"receiver_wallet_id" binding:"required"`
	Amount           uint64 `json:"amount" binding:"required,gt=0"`
	Note             string `json:"note"`
	Password         string `json:"password" binding:"required"`
}

// SendTransaction creates and broadcasts a new transaction
func SendTransaction(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	walletID, _ := middleware.GetWalletID(c)

	var req SendMoneyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user
	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check balance
	balance, err := blockchain.CalculateWalletBalance(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get balance"})
		return
	}

	if balance < req.Amount {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Insufficient balance",
			"balance": balance,
			"required": req.Amount,
		})
		return
	}

	// Decrypt private key
	privateKeyHex, err := crypto.DecryptPrivateKey(user.EncryptedPrivateKey, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	// Select UTXOs for the transaction
	selectedInputs, totalSelected, err := blockchain.SelectUTXOsForAmount(walletID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate change
	var changeOutput *blockchain.UTXOOutput
	if totalSelected > req.Amount {
		changeOutput = &blockchain.UTXOOutput{
			WalletID: walletID,
			Amount:   totalSelected - req.Amount,
		}
	}

	// Create transaction
	tx, err := blockchain.NewTransaction(
		walletID,
		req.ReceiverWalletID,
		req.Amount,
		req.Note,
		privateKeyHex,
		selectedInputs,
		changeOutput,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to create transaction: %v", err)})
		return
	}

	// Add to blockchain (pending pool)
	bc := blockchain.GetBlockchain()
	if err := bc.AddTransaction(*tx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to add transaction: %v", err)})
		return
	}

	// Log the transaction
	models.CreateSystemLog(&user.ID, "TRANSACTION_SENT", 
		fmt.Sprintf("Sent %d to %s", req.Amount, req.ReceiverWalletID), 
		c.ClientIP(), true)

	c.JSON(http.StatusCreated, gin.H{
		"message":        "Transaction created successfully",
		"transaction_id": tx.TxID,
		"status":         "pending",
		"transaction":    tx,
	})
}

// GetTransactionHistory returns transaction history for the user
func GetTransactionHistory(c *gin.Context) {
	walletID, _ := middleware.GetWalletID(c)

	var transactions []models.Transaction
	if err := models.DB.Where("sender_wallet_id = ? OR receiver_wallet_id = ?", walletID, walletID).
		Order("timestamp desc").
		Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transactions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id":    walletID,
		"transactions": transactions,
		"count":        len(transactions),
	})
}

// GetTransaction returns a specific transaction by ID
func GetTransaction(c *gin.Context) {
	txID := c.Param("tx_id")

	var transaction models.Transaction
	if err := models.DB.Where("tx_id = ?", txID).First(&transaction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// GetPendingTransactions returns all pending transactions
func GetPendingTransactions(c *gin.Context) {
	bc := blockchain.GetBlockchain()

	c.JSON(http.StatusOK, gin.H{
		"pending_transactions": bc.PendingTransactions,
		"count":                len(bc.PendingTransactions),
	})
}

// EstimateFee estimates the transaction fee (currently 0)
func EstimateFee(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"fee":          0,
		"fee_per_byte": 0,
		"note":         "This blockchain currently has zero transaction fees",
	})
}
