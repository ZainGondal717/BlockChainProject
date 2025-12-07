package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
)

// CalculateMerkleRoot calculates the Merkle root from a list of transaction IDs
func CalculateMerkleRoot(txIDs []string) string {
	if len(txIDs) == 0 {
		return ""
	}
	
	if len(txIDs) == 1 {
		return txIDs[0]
	}
	
	// Convert transaction IDs to hashes
	var hashes []string
	for _, txID := range txIDs {
		hash := sha256.Sum256([]byte(txID))
		hashes = append(hashes, hex.EncodeToString(hash[:]))
	}
	
	// Build Merkle tree
	return buildMerkleTree(hashes)
}

// buildMerkleTree recursively builds a Merkle tree
func buildMerkleTree(hashes []string) string {
	if len(hashes) == 1 {
		return hashes[0]
	}
	
	// If odd number of hashes, duplicate the last one
	if len(hashes)%2 != 0 {
		hashes = append(hashes, hashes[len(hashes)-1])
	}
	
	// Combine pairs of hashes
	var newLevel []string
	for i := 0; i < len(hashes); i += 2 {
		combined := hashes[i] + hashes[i+1]
		hash := sha256.Sum256([]byte(combined))
		newLevel = append(newLevel, hex.EncodeToString(hash[:]))
	}
	
	// Recursively build the tree
	return buildMerkleTree(newLevel)
}

// VerifyMerkleRoot verifies that a Merkle root is correct for a given set of transaction IDs
func VerifyMerkleRoot(txIDs []string, expectedRoot string) bool {
	calculatedRoot := CalculateMerkleRoot(txIDs)
	return calculatedRoot == expectedRoot
}

// MerkleProof represents a proof that a transaction is in a block
type MerkleProof struct {
	TxID   string   `json:"tx_id"`
	Index  int      `json:"index"`
	Hashes []string `json:"hashes"`
	Root   string   `json:"root"`
}

// GenerateMerkleProof generates a Merkle proof for a transaction
func GenerateMerkleProof(txIDs []string, txIndex int) (*MerkleProof, error) {
	if txIndex < 0 || txIndex >= len(txIDs) {
		return nil, nil
	}
	
	proof := &MerkleProof{
		TxID:   txIDs[txIndex],
		Index:  txIndex,
		Hashes: []string{},
	}
	
	// Convert transaction IDs to hashes
	var hashes []string
	for _, txID := range txIDs {
		hash := sha256.Sum256([]byte(txID))
		hashes = append(hashes, hex.EncodeToString(hash[:]))
	}
	
	// Build proof
	currentIndex := txIndex
	for len(hashes) > 1 {
		if len(hashes)%2 != 0 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}
		
		// Get sibling hash
		siblingIndex := currentIndex
		if currentIndex%2 == 0 {
			siblingIndex++
		} else {
			siblingIndex--
		}
		
		if siblingIndex < len(hashes) {
			proof.Hashes = append(proof.Hashes, hashes[siblingIndex])
		}
		
		// Move to next level
		var newLevel []string
		for i := 0; i < len(hashes); i += 2 {
			combined := hashes[i] + hashes[i+1]
			hash := sha256.Sum256([]byte(combined))
			newLevel = append(newLevel, hex.EncodeToString(hash[:]))
		}
		
		hashes = newLevel
		currentIndex = currentIndex / 2
	}
	
	proof.Root = hashes[0]
	return proof, nil
}

// VerifyMerkleProof verifies a Merkle proof
func VerifyMerkleProof(proof *MerkleProof) bool {
	if proof == nil {
		return false
	}
	
	// Start with transaction hash
	hash := sha256.Sum256([]byte(proof.TxID))
	current := hex.EncodeToString(hash[:])
	
	index := proof.Index
	
	// Combine with sibling hashes
	for _, siblingHash := range proof.Hashes {
		var combined string
		if index%2 == 0 {
			combined = current + siblingHash
		} else {
			combined = siblingHash + current
		}
		
		hash := sha256.Sum256([]byte(combined))
		current = hex.EncodeToString(hash[:])
		index = index / 2
	}
	
	return current == proof.Root
}
