package models

import (
	"time"
)

type User struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	Email               string    `gorm:"uniqueIndex;not null" json:"email"`
	FullName            string    `gorm:"not null" json:"full_name"`
	CNIC                string    `gorm:"uniqueIndex" json:"cnic"`
	WalletID            string    `gorm:"uniqueIndex;not null" json:"wallet_id"` // SHA256(PublicKey)
	PublicKey           string    `gorm:"type:text;not null" json:"public_key"`  // Ed25519 public key (hex)
	EncryptedPrivateKey string    `gorm:"type:text;not null" json:"-"`           // AES-256-GCM encrypted private key
	SupabaseUID         string    `gorm:"uniqueIndex" json:"supabase_uid"`       // Supabase Auth UID
	ZakatEnabled        bool      `gorm:"default:true" json:"zakat_enabled"`
	LastZakatDate       time.Time `json:"last_zakat_date"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type Beneficiary struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	Name       string    `gorm:"not null" json:"name"`
	WalletID   string    `gorm:"not null" json:"wallet_id"`
	Note       string    `json:"note"`
	IsFavorite bool      `gorm:"default:false" json:"is_favorite"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SystemLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    *uint     `gorm:"index" json:"user_id,omitempty"`
	Action    string    `gorm:"not null;index" json:"action"` // LOGIN, FAILED_LOGIN, TRANSACTION, MINING, ZAKAT, etc.
	Details   string    `gorm:"type:text" json:"details"`
	IPAddress string    `json:"ip_address"`
	Success   bool      `gorm:"default:true" json:"success"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

type ZakatRecord struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	WalletID      string    `gorm:"not null;index" json:"wallet_id"`
	Amount        uint64    `gorm:"not null" json:"amount"`         // Amount deducted (in satoshis)
	BalanceBefore uint64    `gorm:"not null" json:"balance_before"` // Balance before deduction
	TransactionID string    `gorm:"index" json:"transaction_id"`    // Reference to the zakat transaction
	CreatedAt     time.Time `gorm:"index" json:"created_at"`
}

// TableName overrides
func (User) TableName() string {
	return "users"
}

func (Beneficiary) TableName() string {
	return "beneficiaries"
}

func (SystemLog) TableName() string {
	return "system_logs"
}

func (ZakatRecord) TableName() string {
	return "zakat_records"
}

// Helper methods

func (u *User) GetBalance() (uint64, error) {
	var total uint64
	var utxos []UTXO
	if err := DB.Where("wallet_id = ? AND spent = ?", u.WalletID, false).Find(&utxos).Error; err != nil {
		return 0, err
	}
	for _, utxo := range utxos {
		total += utxo.Amount
	}
	return total, nil
}

func CreateSystemLog(userID *uint, action, details, ipAddress string, success bool) error {
	log := SystemLog{
		UserID:    userID,
		Action:    action,
		Details:   details,
		IPAddress: ipAddress,
		Success:   success,
	}
	return DB.Create(&log).Error
}
