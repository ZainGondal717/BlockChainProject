package controllers

import (
	"net/http"
	"zakatchain/blockchain"
	"zakatchain/crypto"
	"zakatchain/middleware"
	"zakatchain/models"

	"github.com/gin-gonic/gin"
)

// GetWallet returns wallet information
func GetWallet(c *gin.Context) {
	walletID, exists := middleware.GetWalletID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userID, _ := middleware.GetUserID(c)
	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Calculate balance from UTXOs
	balance, err := blockchain.CalculateWalletBalance(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate balance"})
		return
	}

	// Get UTXOs
	utxos, err := blockchain.GetUTXOsForWallet(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get UTXOs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id":  walletID,
		"public_key": user.PublicKey,
		"balance":    balance,
		"utxo_count": len(utxos),
	})
}

// GetBalance returns the wallet balance
func GetBalance(c *gin.Context) {
	walletID, exists := middleware.GetWalletID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	balance, err := blockchain.CalculateWalletBalance(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate balance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id": walletID,
		"balance":   balance,
	})
}

// GetUTXOs returns all UTXOs for the wallet
func GetUTXOs(c *gin.Context) {
	walletID, exists := middleware.GetWalletID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	utxos, err := blockchain.GetUTXOsForWallet(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get UTXOs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id": walletID,
		"utxos":     utxos,
		"count":     len(utxos),
	})
}

// ExportPrivateKey exports the encrypted private key (requires password)
func ExportPrivateKey(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req struct {
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Verify password by decrypting private key
	privateKeyHex, err := crypto.DecryptPrivateKey(user.EncryptedPrivateKey, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	// Log the export
	models.CreateSystemLog(&user.ID, "PRIVATE_KEY_EXPORT", "Private key exported", c.ClientIP(), true)

	c.JSON(http.StatusOK, gin.H{
		"private_key": privateKeyHex,
		"public_key":  user.PublicKey,
		"wallet_id":   user.WalletID,
		"warning":     "Keep this private key secure! Never share it with anyone.",
	})
}

// ImportPrivateKey imports a private key (for wallet recovery)
func ImportPrivateKey(c *gin.Context) {
	var req struct {
		PrivateKey string `json:"private_key" binding:"required"`
		Password   string `json:"password" binding:"required"`
		Email      string `json:"email" binding:"required,email"`
		FullName   string `json:"full_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Derive public key from private key
	publicKeyHex, err := crypto.GetPublicKeyFromPrivate(req.PrivateKey)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid private key"})
		return
	}

	// Generate wallet ID
	walletID := crypto.GenerateWalletID(publicKeyHex)

	// Check if wallet already exists
	var existingUser models.User
	if err := models.DB.Where("wallet_id = ?", walletID).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Wallet already imported"})
		return
	}

	// Encrypt private key
	encryptedPrivateKey, err := crypto.EncryptPrivateKey(req.PrivateKey, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt private key"})
		return
	}

	// Create user
	user := models.User{
		Email:               req.Email,
		FullName:            req.FullName,
		WalletID:            walletID,
		PublicKey:           publicKeyHex,
		EncryptedPrivateKey: encryptedPrivateKey,
		ZakatEnabled:        true,
	}

	if err := models.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Log the import
	models.CreateSystemLog(&user.ID, "WALLET_IMPORT", "Wallet imported from private key", c.ClientIP(), true)

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Wallet imported successfully",
		"wallet_id": walletID,
		"user":      user,
	})
}

// GetWalletInfo gets public information about any wallet
func GetWalletInfo(c *gin.Context) {
	walletID := c.Param("wallet_id")

	balance, err := blockchain.CalculateWalletBalance(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate balance"})
		return
	}

	// Try to find user with this wallet
	var user models.User
	var userName string
	if err := models.DB.Where("wallet_id = ?", walletID).First(&user).Error; err == nil {
		userName = user.FullName
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id": walletID,
		"balance":   balance,
		"name":      userName,
	})
}
