package blockchain

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"
	"zakatchain/models"
)

// Blockchain represents the entire blockchain
type Blockchain struct {
	Blocks              []*Block
	PendingTransactions []Transaction
	Difficulty          int
	MiningReward        uint64
	mu                  sync.RWMutex
}

var (
	instance *Blockchain
	once     sync.Once
)

// GetBlockchain returns the singleton blockchain instance
func GetBlockchain() *Blockchain {
	once.Do(func() {
		difficulty := 5
		if d := os.Getenv("POW_DIFFICULTY"); d != "" {
			if parsed, err := strconv.Atoi(d); err == nil {
				difficulty = parsed
			}
		}
		
		reward := uint64(100000000) // 1 BTC equivalent
		if r := os.Getenv("MINING_REWARD"); r != "" {
			if parsed, err := strconv.ParseUint(r, 10, 64); err == nil {
				reward = parsed
			}
		}
		
		instance = &Blockchain{
			Blocks:              []*Block{},
			PendingTransactions: []Transaction{},
			Difficulty:          difficulty,
			MiningReward:        reward,
		}
	})
	return instance
}

// InitializeGenesisBlock creates and adds the genesis block
func (bc *Blockchain) InitializeGenesisBlock() error {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	
	// Check if genesis block already exists
	if len(bc.Blocks) > 0 {
		return nil
	}
	
	genesisReward := uint64(5000000000) // 50 BTC equivalent for initial distribution
	if r := os.Getenv("GENESIS_REWARD"); r != "" {
		if parsed, err := strconv.ParseUint(r, 10, 64); err == nil {
			genesisReward = parsed
		}
	}
	
	// Use ZAKAT_POOL as genesis wallet (or create a specific genesis wallet)
	genesisWallet := os.Getenv("ZAKAT_POOL_WALLET_ID")
	if genesisWallet == "" {
		genesisWallet = "GENESIS_WALLET_0000000000000000000000000000000000000000000000000000000000"
	}
	
	genesis := NewGenesisBlock(genesisWallet, genesisReward)
	bc.Blocks = append(bc.Blocks, genesis)
	
	// Save genesis block to database
	if err := bc.SaveBlockToDatabase(genesis); err != nil {
		return fmt.Errorf("failed to save genesis block: %w", err)
	}
	
	// Create UTXOs for genesis transaction
	for _, tx := range genesis.Transactions {
		if err := bc.CreateUTXOsFromTransaction(&tx, genesis.Hash); err != nil {
			return fmt.Errorf("failed to create genesis UTXOs: %w", err)
		}
	}
	
	log.Printf("✅ Genesis block created at index 0 with hash: %s", genesis.Hash)
	return nil
}

// AddBlock adds a new block to the blockchain after validation
func (bc *Blockchain) AddBlock(block *Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	
	// Validate block
	if !block.IsValid() {
		return fmt.Errorf("invalid block: hash does not meet difficulty requirement")
	}
	
	// Validate previous hash
	if len(bc.Blocks) > 0 {
		lastBlock := bc.Blocks[len(bc.Blocks)-1]
		if block.PreviousHash != lastBlock.Hash {
			return fmt.Errorf("invalid block: previous hash mismatch")
		}
		if block.Index != lastBlock.Index+1 {
			return fmt.Errorf("invalid block: index mismatch")
		}
	}
	
	// Add block
	bc.Blocks = append(bc.Blocks, block)
	
	// Save to database
	if err := bc.SaveBlockToDatabase(block); err != nil {
		return fmt.Errorf("failed to save block to database: %w", err)
	}
	
	// Process transactions: update UTXOs and mark transactions as confirmed
	for i := range block.Transactions {
		tx := &block.Transactions[i]
		
		// Mark inputs as spent
		if err := bc.SpendUTXOs(tx.Inputs, tx.TxID); err != nil {
			log.Printf("Warning: failed to spend UTXOs for tx %s: %v", tx.TxID, err)
		}
		
		// Create output UTXOs
		if err := bc.CreateUTXOsFromTransaction(tx, block.Hash); err != nil {
			log.Printf("Warning: failed to create UTXOs for tx %s: %v", tx.TxID, err)
		}
		
		// Update transaction status in database
		if err := bc.UpdateTransactionStatus(tx.TxID, "confirmed", block.Hash); err != nil {
			log.Printf("Warning: failed to update transaction status: %v", err)
		}
	}
	
	log.Printf("✅ Block %d added with hash: %s (contains %d transactions)", 
		block.Index, block.Hash, len(block.Transactions))
	
	return nil
}

// MinePendingTransactions mines all pending transactions into a new block
func (bc *Blockchain) MinePendingTransactions(minerWallet string) (*Block, error) {
	bc.mu.Lock()
	
	if len(bc.PendingTransactions) == 0 {
		bc.mu.Unlock()
		return nil, fmt.Errorf("no pending transactions to mine")
	}
	
	// Get transactions to mine
	txsToMine := make([]Transaction, len(bc.PendingTransactions))
	copy(txsToMine, bc.PendingTransactions)
	
	// Clear pending transactions
	bc.PendingTransactions = []Transaction{}
	bc.mu.Unlock()
	
	// Add mining reward transaction
	rewardTx := Transaction{
		TxID:             fmt.Sprintf("reward_%d_%d", time.Now().Unix(), len(bc.Blocks)),
		SenderWalletID:   "MINING_REWARD",
		ReceiverWalletID: minerWallet,
		Amount:           bc.MiningReward,
		Fee:              0,
		Note:             "Mining Reward",
		Type:             "mining_reward",
		PublicKey:        "",
		Signature:        "",
		Timestamp:        time.Now().UTC(),
		Inputs:           []UTXOInput{},
		Outputs: []UTXOOutput{
			{
				WalletID: minerWallet,
				Amount:   bc.MiningReward,
			},
		},
	}
	
	txsToMine = append([]Transaction{rewardTx}, txsToMine...)
	
	// Create new block
	var previousHash string
	var index uint64
	
	bc.mu.RLock()
	if len(bc.Blocks) > 0 {
		lastBlock := bc.Blocks[len(bc.Blocks)-1]
		previousHash = lastBlock.Hash
		index = lastBlock.Index + 1
	}
	bc.mu.RUnlock()
	
	block := NewBlock(index, txsToMine, previousHash, bc.Difficulty, minerWallet)
	
	// Mine the block (PoW)
	log.Printf("⛏️  Mining block %d with %d transactions...", block.Index, len(block.Transactions))
	startTime := time.Now()
	MineBlock(block, bc.Difficulty)
	duration := time.Since(startTime)
	log.Printf("⛏️  Block %d mined in %v (nonce: %d, hash: %s)", 
		block.Index, duration, block.Nonce, block.Hash)
	
	// Add block to blockchain
	if err := bc.AddBlock(block); err != nil {
		return nil, err
	}
	
	return block, nil
}

// AddTransaction adds a transaction to the pending pool after validation
func (bc *Blockchain) AddTransaction(tx Transaction) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	
	// Skip validation for special transactions
	if tx.Type != "genesis" && tx.Type != "mining_reward" && tx.Type != "zakat_deduction" {
		// Verify transaction signature and UTXO availability
		utxoSet := GetUTXOSet()
		if !tx.Verify(utxoSet) {
			return fmt.Errorf("transaction verification failed")
		}
	}
	
	bc.PendingTransactions = append(bc.PendingTransactions, tx)
	
	// Save to database as pending
	if err := bc.SaveTransactionToDatabase(&tx); err != nil {
		return fmt.Errorf("failed to save transaction to database: %w", err)
	}
	
	log.Printf("✅ Transaction %s added to pending pool", tx.TxID)
	return nil
}

// ValidateChain validates the entire blockchain
func (bc *Blockchain) ValidateChain() bool {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	
	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		previousBlock := bc.Blocks[i-1]
		
		// Validate block hash
		if !currentBlock.IsValid() {
			log.Printf("❌ Block %d is invalid", currentBlock.Index)
			return false
		}
		
		// Validate chain link
		if currentBlock.PreviousHash != previousBlock.Hash {
			log.Printf("❌ Block %d has invalid previous hash", currentBlock.Index)
			return false
		}
		
		// Validate index
		if currentBlock.Index != previousBlock.Index+1 {
			log.Printf("❌ Block %d has invalid index", currentBlock.Index)
			return false
		}
	}
	
	return true
}

// GetLatestBlock returns the most recent block
func (bc *Blockchain) GetLatestBlock() *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	
	if len(bc.Blocks) == 0 {
		return nil
	}
	return bc.Blocks[len(bc.Blocks)-1]
}

// GetBalance calculates the balance of a wallet
func (bc *Blockchain) GetBalance(walletID string) uint64 {
	utxos, err := models.GetUTXOsByWallet(walletID)
	if err != nil {
		return 0
	}
	
	var balance uint64
	for _, utxo := range utxos {
		balance += utxo.Amount
	}
	return balance
}

// SaveBlockToDatabase persists a block to the database
func (bc *Blockchain) SaveBlockToDatabase(block *Block) error {
	dbBlock := models.Block{
		Index:        block.Index,
		Timestamp:    block.Timestamp,
		PreviousHash: block.PreviousHash,
		Hash:         block.Hash,
		Nonce:        block.Nonce,
		MerkleRoot:   block.MerkleRoot,
		Difficulty:   block.Difficulty,
		MinerWallet:  block.MinerWallet,
	}
	
	return models.DB.Create(&dbBlock).Error
}

// SaveTransactionToDatabase persists a transaction to the database
func (bc *Blockchain) SaveTransactionToDatabase(tx *Transaction) error {
	inputsJSON, _ := json.Marshal(tx.Inputs)
	outputsJSON, _ := json.Marshal(tx.Outputs)
	
	dbTx := models.Transaction{
		TxID:             tx.TxID,
		BlockHash:        "", // Empty for pending
		SenderWalletID:   tx.SenderWalletID,
		ReceiverWalletID: tx.ReceiverWalletID,
		Amount:           tx.Amount,
		Fee:              tx.Fee,
		Note:             tx.Note,
		Type:             tx.Type,
		PublicKey:        tx.PublicKey,
		Signature:        tx.Signature,
		InputUTXOs:       string(inputsJSON),
		OutputUTXOs:      string(outputsJSON),
		Status:           "pending",
		Timestamp:        tx.Timestamp,
	}
	
	return models.DB.Create(&dbTx).Error
}

// UpdateTransactionStatus updates transaction status in database
func (bc *Blockchain) UpdateTransactionStatus(txID, status, blockHash string) error {
	return models.DB.Model(&models.Transaction{}).
		Where("tx_id = ?", txID).
		Updates(map[string]interface{}{
			"status":     status,
			"block_hash": blockHash,
		}).Error
}

// LoadFromDatabase loads the blockchain from the database
func (bc *Blockchain) LoadFromDatabase() error {
	blocks, err := models.GetAllBlocks()
	if err != nil {
		return err
	}
	
	if len(blocks) == 0 {
		return fmt.Errorf("no blocks found in database")
	}
	
	bc.mu.Lock()
	defer bc.mu.Unlock()
	
	bc.Blocks = []*Block{}
	
	for _, dbBlock := range blocks {
		// Load transactions for this block
		txs, err := models.GetTransactionsByBlockHash(dbBlock.Hash)
		if err != nil {
			return fmt.Errorf("failed to load transactions for block %d: %w", dbBlock.Index, err)
		}
		
		// Convert database transactions to blockchain transactions
		var blockTxs []Transaction
		for _, dbTx := range txs {
			var inputs []UTXOInput
			var outputs []UTXOOutput
			
			json.Unmarshal([]byte(dbTx.InputUTXOs), &inputs)
			json.Unmarshal([]byte(dbTx.OutputUTXOs), &outputs)
			
			blockTxs = append(blockTxs, Transaction{
				TxID:             dbTx.TxID,
				SenderWalletID:   dbTx.SenderWalletID,
				ReceiverWalletID: dbTx.ReceiverWalletID,
				Amount:           dbTx.Amount,
				Fee:              dbTx.Fee,
				Note:             dbTx.Note,
				Type:             dbTx.Type,
				PublicKey:        dbTx.PublicKey,
				Signature:        dbTx.Signature,
				Timestamp:        dbTx.Timestamp,
				Inputs:           inputs,
				Outputs:          outputs,
			})
		}
		
		block := &Block{
			Index:        dbBlock.Index,
			Timestamp:    dbBlock.Timestamp,
			Transactions: blockTxs,
			PreviousHash: dbBlock.PreviousHash,
			Hash:         dbBlock.Hash,
			Nonce:        dbBlock.Nonce,
			MerkleRoot:   dbBlock.MerkleRoot,
			Difficulty:   dbBlock.Difficulty,
			MinerWallet:  dbBlock.MinerWallet,
		}
		
		bc.Blocks = append(bc.Blocks, block)
	}
	
	// Load pending transactions
	pendingTxs, err := models.GetPendingTransactions()
	if err == nil {
		for _, dbTx := range pendingTxs {
			var inputs []UTXOInput
			var outputs []UTXOOutput
			
			json.Unmarshal([]byte(dbTx.InputUTXOs), &inputs)
			json.Unmarshal([]byte(dbTx.OutputUTXOs), &outputs)
			
			bc.PendingTransactions = append(bc.PendingTransactions, Transaction{
				TxID:             dbTx.TxID,
				SenderWalletID:   dbTx.SenderWalletID,
				ReceiverWalletID: dbTx.ReceiverWalletID,
				Amount:           dbTx.Amount,
				Fee:              dbTx.Fee,
				Note:             dbTx.Note,
				Type:             dbTx.Type,
				PublicKey:        dbTx.PublicKey,
				Signature:        dbTx.Signature,
				Timestamp:        dbTx.Timestamp,
				Inputs:           inputs,
				Outputs:          outputs,
			})
		}
	}
	
	return nil
}
