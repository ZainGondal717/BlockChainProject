package models

import (
	"time"
)

type Block struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Index        uint64    `gorm:"uniqueIndex;not null" json:"index"`
	Timestamp    time.Time `gorm:"not null;index" json:"timestamp"`
	PreviousHash string    `gorm:"not null;index" json:"previous_hash"`
	Hash         string    `gorm:"uniqueIndex;not null;index" json:"hash"`
	Nonce        uint64    `gorm:"not null" json:"nonce"`
	MerkleRoot   string    `gorm:"not null" json:"merkle_root"`
	Difficulty   int       `gorm:"not null" json:"difficulty"`
	MinerWallet  string    `gorm:"index" json:"miner_wallet"`
	CreatedAt    time.Time `json:"created_at"`
}

type Transaction struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	TxID             string    `gorm:"uniqueIndex;not null" json:"tx_id"`
	BlockHash        string    `gorm:"index" json:"block_hash"`          // Empty if pending
	SenderWalletID   string    `gorm:"not null;index" json:"sender_wallet_id"`
	ReceiverWalletID string    `gorm:"not null;index" json:"receiver_wallet_id"`
	Amount           uint64    `gorm:"not null" json:"amount"`           // In satoshis
	Fee              uint64    `gorm:"default:0" json:"fee"`             // Transaction fee
	Note             string    `gorm:"type:text" json:"note"`
	Type             string    `gorm:"not null;index" json:"type"`       // "normal", "zakat_deduction", "mining_reward", "genesis"
	PublicKey        string    `gorm:"type:text;not null" json:"public_key"`
	Signature        string    `gorm:"type:text;not null" json:"signature"`
	InputUTXOs       string    `gorm:"type:jsonb" json:"input_utxos"`    // JSON array of UTXO IDs
	OutputUTXOs      string    `gorm:"type:jsonb" json:"output_utxos"`   // JSON array of new UTXO objects
	Status           string    `gorm:"not null;index;default:'pending'" json:"status"` // "pending", "confirmed", "failed"
	Timestamp        time.Time `gorm:"not null;index" json:"timestamp"`
	CreatedAt        time.Time `json:"created_at"`
}

type UTXO struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UTXOID        string    `gorm:"uniqueIndex;not null" json:"utxo_id"` // TxID:OutputIndex
	TransactionID string    `gorm:"not null;index" json:"transaction_id"`
	WalletID      string    `gorm:"not null;index" json:"wallet_id"`
	Amount        uint64    `gorm:"not null" json:"amount"`
	OutputIndex   int       `gorm:"not null" json:"output_index"`
	Spent         bool      `gorm:"not null;index;default:false" json:"spent"`
	SpentInTx     string    `gorm:"index" json:"spent_in_tx"` // TxID where this UTXO was spent
	BlockHash     string    `gorm:"index" json:"block_hash"`
	CreatedAt     time.Time `gorm:"index" json:"created_at"`
}

// TableName overrides
func (Block) TableName() string {
	return "blocks"
}

func (Transaction) TableName() string {
	return "transactions"
}

func (UTXO) TableName() string {
	return "utxos"
}

// Helper methods

func GetBlockByHash(hash string) (*Block, error) {
	var block Block
	err := DB.Where("hash = ?", hash).First(&block).Error
	return &block, err
}

func GetBlockByIndex(index uint64) (*Block, error) {
	var block Block
	err := DB.Where("index = ?", index).First(&block).Error
	return &block, err
}

func GetTransactionsByBlockHash(blockHash string) ([]Transaction, error) {
	var txs []Transaction
	err := DB.Where("block_hash = ?", blockHash).Order("created_at asc").Find(&txs).Error
	return txs, err
}

func GetPendingTransactions() ([]Transaction, error) {
	var txs []Transaction
	err := DB.Where("status = ?", "pending").Order("timestamp asc").Find(&txs).Error
	return txs, err
}

func GetUTXOsByWallet(walletID string) ([]UTXO, error) {
	var utxos []UTXO
	err := DB.Where("wallet_id = ? AND spent = ?", walletID, false).Find(&utxos).Error
	return utxos, err
}

func GetAllBlocks() ([]Block, error) {
	var blocks []Block
	err := DB.Order("index asc").Find(&blocks).Error
	return blocks, err
}
