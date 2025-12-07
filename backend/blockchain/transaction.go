package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
	"zakatchain/crypto"
)

// Transaction represents a blockchain transaction
type Transaction struct {
	TxID             string       `json:"tx_id"`
	SenderWalletID   string       `json:"sender_wallet_id"`
	ReceiverWalletID string       `json:"receiver_wallet_id"`
	Amount           uint64       `json:"amount"` // In satoshis
	Fee              uint64       `json:"fee"`
	Note             string       `json:"note"`
	Type             string       `json:"type"` // "normal", "zakat_deduction", "mining_reward", "genesis"
	PublicKey        string       `json:"public_key"`
	Signature        string       `json:"signature"`
	Timestamp        time.Time    `json:"timestamp"`
	Inputs           []UTXOInput  `json:"inputs"`
	Outputs          []UTXOOutput `json:"outputs"`
}

// UTXOInput represents an input to a transaction (spent UTXO)
type UTXOInput struct {
	UTXOID        string `json:"utxo_id"`
	TransactionID string `json:"transaction_id"`
	OutputIndex   int    `json:"output_index"`
	Amount        uint64 `json:"amount"`
}

// UTXOOutput represents an output of a transaction (new UTXO)
type UTXOOutput struct {
	WalletID string `json:"wallet_id"`
	Amount   uint64 `json:"amount"`
}

// NewTransaction creates a new transaction
func NewTransaction(senderWallet, receiverWallet string, amount uint64, note string, privateKeyHex string, utxoInputs []UTXOInput, changeOutput *UTXOOutput) (*Transaction, error) {
	tx := &Transaction{
		SenderWalletID:   senderWallet,
		ReceiverWalletID: receiverWallet,
		Amount:           amount,
		Fee:              0, // No fees in this implementation
		Note:             note,
		Type:             "normal",
		Timestamp:        time.Now().UTC(),
		Inputs:           utxoInputs,
	}
	
	// Create outputs
	tx.Outputs = []UTXOOutput{
		{
			WalletID: receiverWallet,
			Amount:   amount,
		},
	}
	
	// Add change output if needed
	if changeOutput != nil && changeOutput.Amount > 0 {
		tx.Outputs = append(tx.Outputs, *changeOutput)
	}
	
	// Get public key from private key
	publicKeyHex, err := crypto.GetPublicKeyFromPrivate(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}
	tx.PublicKey = publicKeyHex
	
	// Calculate transaction ID (before signing)
	tx.TxID = tx.CalculateHash()
	
	// Sign the transaction
	signature, err := tx.Sign(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}
	tx.Signature = signature
	
	return tx, nil
}

// CalculateHash calculates the hash of the transaction
func (tx *Transaction) CalculateHash() string {
	data := fmt.Sprintf("%s%s%d%s%d",
		tx.SenderWalletID,
		tx.ReceiverWalletID,
		tx.Amount,
		tx.Note,
		tx.Timestamp.Unix(),
	)
	
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// GetSignatureData returns the data to be signed
func (tx *Transaction) GetSignatureData() string {
	return fmt.Sprintf("%s%s%d%s%d",
		tx.SenderWalletID,
		tx.ReceiverWalletID,
		tx.Amount,
		tx.Note,
		tx.Timestamp.Unix(),
	)
}

// Sign signs the transaction with the private key
func (tx *Transaction) Sign(privateKeyHex string) (string, error) {
	data := tx.GetSignatureData()
	return crypto.SignMessage(data, privateKeyHex)
}

// Verify verifies the transaction signature and UTXO availability
func (tx *Transaction) Verify(utxoSet map[string]*UTXO) bool {
	// Skip verification for special transaction types
	if tx.Type == "genesis" || tx.Type == "mining_reward" {
		return true
	}
	
	// Verify signature
	data := tx.GetSignatureData()
	if !crypto.VerifySignature(data, tx.Signature, tx.PublicKey) {
		fmt.Printf("Transaction %s: signature verification failed\n", tx.TxID)
		return false
	}
	
	// Verify wallet ID matches public key
	walletID := crypto.GenerateWalletID(tx.PublicKey)
	if walletID != tx.SenderWalletID {
		fmt.Printf("Transaction %s: wallet ID mismatch\n", tx.TxID)
		return false
	}
	
	// Verify inputs exist and are unspent
	var totalInput uint64
	for _, input := range tx.Inputs {
		utxo, exists := utxoSet[input.UTXOID]
		if !exists {
			fmt.Printf("Transaction %s: UTXO %s not found\n", tx.TxID, input.UTXOID)
			return false
		}
		
		if utxo.Spent {
			fmt.Printf("Transaction %s: UTXO %s already spent\n", tx.TxID, input.UTXOID)
			return false
		}
		
		if utxo.WalletID != tx.SenderWalletID {
			fmt.Printf("Transaction %s: UTXO %s does not belong to sender\n", tx.TxID, input.UTXOID)
			return false
		}
		
		totalInput += utxo.Amount
	}
	
	// Verify outputs
	var totalOutput uint64
	for _, output := range tx.Outputs {
		totalOutput += output.Amount
	}
	
	// Check balance (input >= output + fee)
	if totalInput < totalOutput+tx.Fee {
		fmt.Printf("Transaction %s: insufficient funds (input: %d, output: %d, fee: %d)\n", 
			tx.TxID, totalInput, totalOutput, tx.Fee)
		return false
	}
	
	return true
}

// Serialize converts the transaction to JSON
func (tx *Transaction) Serialize() ([]byte, error) {
	return json.Marshal(tx)
}

// DeserializeTransaction converts JSON to a Transaction
func DeserializeTransaction(data []byte) (*Transaction, error) {
	var tx Transaction
	err := json.Unmarshal(data, &tx)
	return &tx, err
}

// CreateZakatTransaction creates a special zakat deduction transaction
func CreateZakatTransaction(senderWallet string, amount uint64, privateKeyHex string, utxoInputs []UTXOInput, changeOutput *UTXOOutput) (*Transaction, error) {
	zakatPoolWallet := "ZAKAT_POOL_0000000000000000000000000000000000000000000000000000000000000000"
	
	tx := &Transaction{
		SenderWalletID:   senderWallet,
		ReceiverWalletID: zakatPoolWallet,
		Amount:           amount,
		Fee:              0,
		Note:             fmt.Sprintf("Auto Zakat Deduction (2.5%%) - %s", time.Now().Format("2006-01-02")),
		Type:             "zakat_deduction",
		Timestamp:        time.Now().UTC(),
		Inputs:           utxoInputs,
	}
	
	// Create outputs
	tx.Outputs = []UTXOOutput{
		{
			WalletID: zakatPoolWallet,
			Amount:   amount,
		},
	}
	
	// Add change output if needed
	if changeOutput != nil && changeOutput.Amount > 0 {
		tx.Outputs = append(tx.Outputs, *changeOutput)
	}
	
	// Get public key
	publicKeyHex, err := crypto.GetPublicKeyFromPrivate(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}
	tx.PublicKey = publicKeyHex
	
	// Calculate transaction ID
	tx.TxID = tx.CalculateHash()
	
	// Sign the transaction
	signature, err := tx.Sign(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}
	tx.Signature = signature
	
	return tx, nil
}
