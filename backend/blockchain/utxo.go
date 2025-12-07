package blockchain

import (
	"fmt"
	"log"
	"sync"
	"zakatchain/models"
)

// UTXO represents an Unspent Transaction Output
type UTXO struct {
	UTXOID        string `json:"utxo_id"` // Format: TxID:OutputIndex
	TransactionID string `json:"transaction_id"`
	WalletID      string `json:"wallet_id"`
	Amount        uint64 `json:"amount"`
	OutputIndex   int    `json:"output_index"`
	Spent         bool   `json:"spent"`
	SpentInTx     string `json:"spent_in_tx"`
	BlockHash     string `json:"block_hash"`
}

var (
	utxoSet   = make(map[string]*UTXO)
	utxoMutex sync.RWMutex
)

// GetUTXOSet returns the current UTXO set
func GetUTXOSet() map[string]*UTXO {
	utxoMutex.RLock()
	defer utxoMutex.RUnlock()
	
	// Return a copy to prevent concurrent modification
	copy := make(map[string]*UTXO)
	for k, v := range utxoSet {
		copy[k] = v
	}
	return copy
}

// LoadUTXOSet loads the UTXO set from the database
func LoadUTXOSet() error {
	utxoMutex.Lock()
	defer utxoMutex.Unlock()
	
	var dbUTXOs []models.UTXO
	if err := models.DB.Where("spent = ?", false).Find(&dbUTXOs).Error; err != nil {
		return err
	}
	
	utxoSet = make(map[string]*UTXO)
	for _, dbUtxo := range dbUTXOs {
		utxoSet[dbUtxo.UTXOID] = &UTXO{
			UTXOID:        dbUtxo.UTXOID,
			TransactionID: dbUtxo.TransactionID,
			WalletID:      dbUtxo.WalletID,
			Amount:        dbUtxo.Amount,
			OutputIndex:   dbUtxo.OutputIndex,
			Spent:         dbUtxo.Spent,
			SpentInTx:     dbUtxo.SpentInTx,
			BlockHash:     dbUtxo.BlockHash,
		}
	}
	
	log.Printf("Loaded %d UTXOs from database", len(utxoSet))
	return nil
}

// CreateUTXOsFromTransaction creates UTXOs from a transaction's outputs
func (bc *Blockchain) CreateUTXOsFromTransaction(tx *Transaction, blockHash string) error {
	utxoMutex.Lock()
	defer utxoMutex.Unlock()
	
	for idx, output := range tx.Outputs {
		utxoID := fmt.Sprintf("%s:%d", tx.TxID, idx)
		
		utxo := &UTXO{
			UTXOID:        utxoID,
			TransactionID: tx.TxID,
			WalletID:      output.WalletID,
			Amount:        output.Amount,
			OutputIndex:   idx,
			Spent:         false,
			BlockHash:     blockHash,
		}
		
		// Add to in-memory set
		utxoSet[utxoID] = utxo
		
		// Save to database
		dbUtxo := models.UTXO{
			UTXOID:        utxo.UTXOID,
			TransactionID: utxo.TransactionID,
			WalletID:      utxo.WalletID,
			Amount:        utxo.Amount,
			OutputIndex:   utxo.OutputIndex,
			Spent:         false,
			BlockHash:     blockHash,
		}
		
		if err := models.DB.Create(&dbUtxo).Error; err != nil {
			return fmt.Errorf("failed to save UTXO %s: %w", utxoID, err)
		}
	}
	
	return nil
}

// SpendUTXOs marks UTXOs as spent
func (bc *Blockchain) SpendUTXOs(inputs []UTXOInput, spentInTx string) error {
	utxoMutex.Lock()
	defer utxoMutex.Unlock()
	
	for _, input := range inputs {
		// Update in-memory set
		if utxo, exists := utxoSet[input.UTXOID]; exists {
			utxo.Spent = true
			utxo.SpentInTx = spentInTx
		}
		
		// Update database
		if err := models.DB.Model(&models.UTXO{}).
			Where("utxo_id = ?", input.UTXOID).
			Updates(map[string]interface{}{
				"spent":       true,
				"spent_in_tx": spentInTx,
			}).Error; err != nil {
			return fmt.Errorf("failed to mark UTXO %s as spent: %w", input.UTXOID, err)
		}
	}
	
	return nil
}

// GetUTXOsForWallet returns all unspent UTXOs for a wallet
func GetUTXOsForWallet(walletID string) ([]*UTXO, error) {
	dbUTXOs, err := models.GetUTXOsByWallet(walletID)
	if err != nil {
		return nil, err
	}
	
	var utxos []*UTXO
	for _, dbUtxo := range dbUTXOs {
		utxos = append(utxos, &UTXO{
			UTXOID:        dbUtxo.UTXOID,
			TransactionID: dbUtxo.TransactionID,
			WalletID:      dbUtxo.WalletID,
			Amount:        dbUtxo.Amount,
			OutputIndex:   dbUtxo.OutputIndex,
			Spent:         dbUtxo.Spent,
			SpentInTx:     dbUtxo.SpentInTx,
			BlockHash:     dbUtxo.BlockHash,
		})
	}
	
	return utxos, nil
}

// SelectUTXOsForAmount selects UTXOs for a transaction (greedy algorithm)
func SelectUTXOsForAmount(walletID string, amount uint64) ([]UTXOInput, uint64, error) {
	utxos, err := GetUTXOsForWallet(walletID)
	if err != nil {
		return nil, 0, err
	}
	
	if len(utxos) == 0 {
		return nil, 0, fmt.Errorf("no UTXOs available for wallet %s", walletID)
	}
	
	var selectedInputs []UTXOInput
	var totalSelected uint64
	
	// Greedy selection: pick UTXOs until we have enough
	for _, utxo := range utxos {
		selectedInputs = append(selectedInputs, UTXOInput{
			UTXOID:        utxo.UTXOID,
			TransactionID: utxo.TransactionID,
			OutputIndex:   utxo.OutputIndex,
			Amount:        utxo.Amount,
		})
		totalSelected += utxo.Amount
		
		if totalSelected >= amount {
			break
		}
	}
	
	if totalSelected < amount {
		return nil, 0, fmt.Errorf("insufficient funds: need %d, have %d", amount, totalSelected)
	}
	
	return selectedInputs, totalSelected, nil
}

// CalculateWalletBalance calculates the total balance from UTXOs
func CalculateWalletBalance(walletID string) (uint64, error) {
	utxos, err := GetUTXOsForWallet(walletID)
	if err != nil {
		return 0, err
	}
	
	var balance uint64
	for _, utxo := range utxos {
		balance += utxo.Amount
	}
	
	return balance, nil
}
