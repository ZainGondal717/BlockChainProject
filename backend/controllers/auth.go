package controllers

import (
	"net/http"
	"os"
	"time"
	"zakatchain/crypto"
	"zakatchain/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	FullName string `json:"full_name" binding:"required"`
	CNIC     string `json:"cnic"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token    string      `json:"token"`
	User     models.User `json:"user"`
	WalletID string      `json:"wallet_id"`
}

// Register creates a new user account with wallet
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := models.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
		return
	}

	// Generate Ed25519 key pair
	publicKeyHex, privateKeyHex, err := crypto.GenerateKeyPair()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate key pair"})
		return
	}

	// Generate wallet ID from public key
	walletID := crypto.GenerateWalletID(publicKeyHex)

	// Encrypt private key with user's password
	encryptedPrivateKey, err := crypto.EncryptPrivateKey(privateKeyHex, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt private key"})
		return
	}

	// Create user
	user := models.User{
		Email:               req.Email,
		FullName:            req.FullName,
		CNIC:                req.CNIC,
		WalletID:            walletID,
		PublicKey:           publicKeyHex,
		EncryptedPrivateKey: encryptedPrivateKey,
		ZakatEnabled:        true,
	}

	if err := models.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Log registration
	models.CreateSystemLog(&user.ID, "REGISTER", "User registered successfully", c.ClientIP(), true)

	// Generate JWT token
	token, err := generateToken(user.ID, user.Email, user.WalletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "User registered successfully",
		"token":    token,
		"user":     user,
		"wallet_id": walletID,
	})
}

// Login authenticates a user
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	var foundUser bool

	// Try database first, fall back to mock storage
	if models.IsDBConnected {
		// Database mode
		if err := models.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
			models.CreateSystemLog(nil, "FAILED_LOGIN", "User not found: "+req.Email, c.ClientIP(), false)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		foundUser = true

		// Verify password by attempting to decrypt private key
		_, err := crypto.DecryptPrivateKey(user.EncryptedPrivateKey, req.Password)
		if err != nil {
			models.CreateSystemLog(&user.ID, "FAILED_LOGIN", "Invalid password", c.ClientIP(), false)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
	} else {
		// Mock storage mode (no database)
		mockStorage := models.GetMockStorage()
		userPtr, exists := mockStorage.FindUserByEmail(req.Email)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		user = *userPtr
		foundUser = true

		// In mock mode, password is hardcoded to "12345678"
		if req.Password != "12345678" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
	}

	if !foundUser {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Log successful login (skip if no database)
	if models.IsDBConnected {
		models.CreateSystemLog(&user.ID, "LOGIN", "User logged in successfully", c.ClientIP(), true)
	}

	// Generate JWT token
	token, err := generateToken(user.ID, user.Email, user.WalletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token:    token,
		User:     user,
		WalletID: user.WalletID,
	})
}

// GetProfile returns the current user's profile
func GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdateProfile updates user profile
func UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		FullName     string `json:"full_name"`
		CNIC         string `json:"cnic"`
		ZakatEnabled *bool  `json:"zakat_enabled"`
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

	// Update fields
	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.CNIC != "" {
		user.CNIC = req.CNIC
	}
	if req.ZakatEnabled != nil {
		user.ZakatEnabled = *req.ZakatEnabled
	}

	if err := models.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile updated successfully",
		"user":    user,
	})
}

// generateToken generates a JWT token
func generateToken(userID uint, email, walletID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID,
		"email":     email,
		"wallet_id": walletID,
		"exp":       time.Now().Add(24 * time.Hour).Unix(),
		"iat":       time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

// VerifyToken verifies a JWT token (for testing)
func VerifyToken(c *gin.Context) {
	userID, _ := c.Get("user_id")
	email, _ := c.Get("email")
	walletID, _ := c.Get("wallet_id")

	c.JSON(http.StatusOK, gin.H{
		"valid":     true,
		"user_id":   userID,
		"email":     email,
		"wallet_id": walletID,
	})
}
