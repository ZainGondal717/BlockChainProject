package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// Block represents a block in the blockchain
type Block struct {
	Index        uint64        `json:"index"`
	Timestamp    time.Time     `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PreviousHash string        `json:"previous_hash"`
	Hash         string        `json:"hash"`
	Nonce        uint64        `json:"nonce"`
	MerkleRoot   string        `json:"merkle_root"`
	Difficulty   int           `json:"difficulty"`
	MinerWallet  string        `json:"miner_wallet"`
}

// NewBlock creates a new block with the given transactions
func NewBlock(index uint64, transactions []Transaction, previousHash string, difficulty int, minerWallet string) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().UTC(),
		Transactions: transactions,
		PreviousHash: previousHash,
		Nonce:        0,
		Difficulty:   difficulty,
		MinerWallet:  minerWallet,
	}
	
	// Calculate Merkle root
	block.MerkleRoot = block.CalculateMerkleRoot()
	
	return block
}

// CalculateHash calculates the SHA-256 hash of the block
func (b *Block) CalculateHash() string {
	// Create a deterministic representation of the block
	data := fmt.Sprintf("%d%s%s%s%d%d",
		b.Index,
		b.Timestamp.Format(time.RFC3339Nano),
		b.MerkleRoot,
		b.PreviousHash,
		b.Nonce,
		b.Difficulty,
	)
	
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// CalculateMerkleRoot calculates the Merkle root of all transactions
func (b *Block) CalculateMerkleRoot() string {
	if len(b.Transactions) == 0 {
		return ""
	}
	
	// Get all transaction IDs
	var txIDs []string
	for _, tx := range b.Transactions {
		txIDs = append(txIDs, tx.TxID)
	}
	
	return CalculateMerkleRoot(txIDs)
}

// IsValid checks if the block hash is valid according to PoW difficulty
func (b *Block) IsValid() bool {
	// Recalculate hash
	calculatedHash := b.CalculateHash()
	
	// Check if hash matches
	if calculatedHash != b.Hash {
		return false
	}
	
	// Check if hash meets difficulty requirement
	return HasValidProofOfWork(b.Hash, b.Difficulty)
}

// Serialize converts the block to JSON
func (b *Block) Serialize() ([]byte, error) {
	return json.Marshal(b)
}

// DeserializeBlock converts JSON to a Block
func DeserializeBlock(data []byte) (*Block, error) {
	var block Block
	err := json.Unmarshal(data, &block)
	return &block, err
}

// NewGenesisBlock creates the first block in the blockchain
func NewGenesisBlock(genesisWallet string, reward uint64) *Block {
	// Create genesis transaction
	genesisTx := Transaction{
		TxID:             "genesis",
		SenderWalletID:   "GENESIS",
		ReceiverWalletID: genesisWallet,
		Amount:           reward,
		Fee:              0,
		Note:             "Genesis Block - Initial Distribution",
		Type:             "genesis",
		PublicKey:        "",
		Signature:        "",
		Timestamp:        time.Now().UTC(),
		Inputs:           []UTXOInput{},
		Outputs: []UTXOOutput{
			{
				WalletID: genesisWallet,
				Amount:   reward,
			},
		},
	}
	
	block := &Block{
		Index:        0,
		Timestamp:    time.Now().UTC(),
		Transactions: []Transaction{genesisTx},
		PreviousHash: "0",
		Nonce:        0,
		Difficulty:   5,
		MinerWallet:  genesisWallet,
	}
	
	block.MerkleRoot = block.CalculateMerkleRoot()
	
	// Mine the genesis block
	MineBlock(block, 5)
	
	return block
}

// GetTransactionByID finds a transaction in the block by ID
func (b *Block) GetTransactionByID(txID string) *Transaction {
	for i := range b.Transactions {
		if b.Transactions[i].TxID == txID {
			return &b.Transactions[i]
		}
	}
	return nil
}

// ValidateTransactions validates all transactions in the block
func (b *Block) ValidateTransactions(utxoSet map[string]*UTXO) bool {
	for _, tx := range b.Transactions {
		// Skip validation for genesis and mining reward transactions
		if tx.Type == "genesis" || tx.Type == "mining_reward" {
			continue
		}
		
		if !tx.Verify(utxoSet) {
			return false
		}
	}
	return true
}
