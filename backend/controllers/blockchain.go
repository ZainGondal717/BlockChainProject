package controllers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"zakatchain/blockchain"
	"zakatchain/middleware"
	"zakatchain/models"

	"github.com/gin-gonic/gin"
)

// GetBlocks returns all blocks or paginated blocks
func GetBlocks(c *gin.Context) {
	bc := blockchain.GetBlockchain()

	// Parse pagination parameters
	page := 1
	limit := 10

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	totalBlocks := len(bc.Blocks)
	start := (page - 1) * limit
	end := start + limit

	if start >= totalBlocks {
		c.JSON(http.StatusOK, gin.H{
			"blocks":       []interface{}{},
			"total":        totalBlocks,
			"page":         page,
			"limit":        limit,
			"total_pages":  (totalBlocks + limit - 1) / limit,
		})
		return
	}

	if end > totalBlocks {
		end = totalBlocks
	}

	blocks := bc.Blocks[start:end]

	c.JSON(http.StatusOK, gin.H{
		"blocks":      blocks,
		"total":       totalBlocks,
		"page":        page,
		"limit":       limit,
		"total_pages": (totalBlocks + limit - 1) / limit,
	})
}

// GetBlock returns a specific block by hash or index
func GetBlock(c *gin.Context) {
	identifier := c.Param("id")

	bc := blockchain.GetBlockchain()

	// Try to parse as index first
	if index, err := strconv.ParseUint(identifier, 10, 64); err == nil {
		if int(index) < len(bc.Blocks) {
			block := bc.Blocks[index]
			c.JSON(http.StatusOK, block)
			return
		}
	}

	// Try to find by hash
	for _, block := range bc.Blocks {
		if block.Hash == identifier {
			c.JSON(http.StatusOK, block)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Block not found"})
}

// GetLatestBlock returns the most recent block
func GetLatestBlock(c *gin.Context) {
	bc := blockchain.GetBlockchain()
	latestBlock := bc.GetLatestBlock()

	if latestBlock == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No blocks found"})
		return
	}

	c.JSON(http.StatusOK, latestBlock)
}

// MineBlock mines pending transactions into a new block
func MineBlock(c *gin.Context) {
	walletID, exists := middleware.GetWalletID(c)
	if !exists {
		// Allow anonymous mining too
		walletID = "ANONYMOUS_MINER"
	}

	bc := blockchain.GetBlockchain()

	if len(bc.PendingTransactions) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No pending transactions to mine"})
		return
	}

	log.Printf("⛏️  Mining request from wallet: %s", walletID)

	// Mine in a goroutine and return immediately
	go func() {
		block, err := bc.MinePendingTransactions(walletID)
		if err != nil {
			log.Printf("❌ Mining failed: %v", err)
			return
		}
		log.Printf("✅ Block mined successfully: %s", block.Hash)

		// Log mining event
		userID, _ := middleware.GetUserID(c)
		if userID != 0 {
			models.CreateSystemLog(&userID, "MINING", 
				fmt.Sprintf("Mined block %d with %d transactions", block.Index, len(block.Transactions)), 
				c.ClientIP(), true)
		}
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Mining started",
		"status":  "processing",
	})
}

// GetBlockchainStats returns blockchain statistics
func GetBlockchainStats(c *gin.Context) {
	bc := blockchain.GetBlockchain()

	var totalTransactions int64
	models.DB.Model(&models.Transaction{}).Count(&totalTransactions)

	var confirmedTransactions int64
	models.DB.Model(&models.Transaction{}).Where("status = ?", "confirmed").Count(&confirmedTransactions)

	var totalUTXOs int64
	models.DB.Model(&models.UTXO{}).Where("spent = ?", false).Count(&totalUTXOs)

	latestBlock := bc.GetLatestBlock()
	var difficulty int
	if latestBlock != nil {
		difficulty = latestBlock.Difficulty
	}

	c.JSON(http.StatusOK, gin.H{
		"total_blocks":          len(bc.Blocks),
		"pending_transactions":  len(bc.PendingTransactions),
		"total_transactions":    totalTransactions,
		"confirmed_transactions": confirmedTransactions,
		"total_utxos":           totalUTXOs,
		"current_difficulty":    difficulty,
		"chain_valid":           bc.ValidateChain(),
	})
}

// ValidateBlockchain validates the entire blockchain
func ValidateBlockchain(c *gin.Context) {
	bc := blockchain.GetBlockchain()
	isValid := bc.ValidateChain()

	c.JSON(http.StatusOK, gin.H{
		"valid":        isValid,
		"total_blocks": len(bc.Blocks),
	})
}

// GetBlockTransactions returns all transactions in a block
func GetBlockTransactions(c *gin.Context) {
	blockHash := c.Param("hash")

	transactions, err := models.GetTransactionsByBlockHash(blockHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transactions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"block_hash":   blockHash,
		"transactions": transactions,
		"count":        len(transactions),
	})
}
