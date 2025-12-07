package blockchain

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// MineBlock performs Proof of Work on a block
func MineBlock(block *Block, difficulty int) {
	startTime := time.Now()
	attempts := uint64(0)
	
	for {
		block.Hash = block.CalculateHash()
		attempts++
		
		if HasValidProofOfWork(block.Hash, difficulty) {
			duration := time.Since(startTime)
			hashRate := float64(attempts) / duration.Seconds()
			log.Printf("✅ Block mined! Nonce: %d, Hash: %s, Time: %v, Hash Rate: %.2f H/s", 
				block.Nonce, block.Hash, duration, hashRate)
			return
		}
		
		block.Nonce++
		
		// Log progress every 100,000 attempts
		if attempts%100000 == 0 {
			elapsed := time.Since(startTime)
			hashRate := float64(attempts) / elapsed.Seconds()
			log.Printf("⛏️  Mining... Attempts: %d, Time: %v, Hash Rate: %.2f H/s, Current hash: %s", 
				attempts, elapsed, hashRate, block.Hash[:10]+"...")
		}
	}
}

// HasValidProofOfWork checks if a hash meets the difficulty requirement
func HasValidProofOfWork(hash string, difficulty int) bool {
	prefix := strings.Repeat("0", difficulty)
	return strings.HasPrefix(hash, prefix)
}

// CalculateDynamicDifficulty adjusts difficulty based on block time
// This is a simplified version - in production, you'd look at the last N blocks
func CalculateDynamicDifficulty(blockchain *Blockchain, targetBlockTime time.Duration) int {
	if len(blockchain.Blocks) < 2 {
		return blockchain.Difficulty
	}
	
	// Get last two blocks
	lastBlock := blockchain.Blocks[len(blockchain.Blocks)-1]
	prevBlock := blockchain.Blocks[len(blockchain.Blocks)-2]
	
	// Calculate actual time taken
	actualTime := lastBlock.Timestamp.Sub(prevBlock.Timestamp)
	
	// Adjust difficulty
	currentDifficulty := blockchain.Difficulty
	
	// If blocks are being mined too fast, increase difficulty
	if actualTime < targetBlockTime/2 {
		currentDifficulty++
		log.Printf("📈 Increasing difficulty to %d (blocks too fast: %v)", currentDifficulty, actualTime)
	} else if actualTime > targetBlockTime*2 {
		// If blocks are being mined too slow, decrease difficulty
		if currentDifficulty > 1 {
			currentDifficulty--
			log.Printf("📉 Decreasing difficulty to %d (blocks too slow: %v)", currentDifficulty, actualTime)
		}
	}
	
	return currentDifficulty
}

// ValidateProofOfWork validates that a block's hash meets the difficulty requirement
func ValidateProofOfWork(block *Block) error {
	// Recalculate hash
	calculatedHash := block.CalculateHash()
	
	if calculatedHash != block.Hash {
		return fmt.Errorf("hash mismatch: calculated %s, stored %s", calculatedHash, block.Hash)
	}
	
	// Check difficulty
	if !HasValidProofOfWork(block.Hash, block.Difficulty) {
		return fmt.Errorf("hash does not meet difficulty requirement: %s (difficulty: %d)", 
			block.Hash, block.Difficulty)
	}
	
	return nil
}

// EstimateMiningTime estimates how long it will take to mine a block
func EstimateMiningTime(difficulty int, hashRate float64) time.Duration {
	// Calculate number of possible hashes
	possibleHashes := 1 << (4 * difficulty) // 16^difficulty
	
	// Estimate attempts needed (average is half of possible hashes)
	expectedAttempts := float64(possibleHashes) / 2
	
	// Calculate time
	seconds := expectedAttempts / hashRate
	return time.Duration(seconds) * time.Second
}
