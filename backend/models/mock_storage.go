package models

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// MockStorage holds in-memory data for no-database mode
type MockStorage struct {
	Users map[string]*User // key is email
	mu    sync.RWMutex
}

var mockStorage *MockStorage
var mockOnce sync.Once

// GetMockStorage returns the singleton mock storage instance
func GetMockStorage() *MockStorage {
	mockOnce.Do(func() {
		mockStorage = &MockStorage{
			Users: make(map[string]*User),
		}
		
		// Initialize with default user
		initDefaultUser()
	})
	return mockStorage
}

// initDefaultUser creates the default test user
func initDefaultUser() {
	// Generate Ed25519 key pair for default user
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return
	}

	// Calculate wallet ID (SHA256 of public key)
	hash := sha256.Sum256(publicKey)
	walletID := hex.EncodeToString(hash[:])

	// Hash the password for storage (simulating what would be in DB)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	if err != nil {
		return
	}

	// Create default user
	defaultUser := &User{
		ID:                  1,
		Email:               "asad12@gmail.com",
		FullName:            "Default Test User",
		CNIC:                "00000-0000000-0",
		WalletID:            walletID,
		PublicKey:           hex.EncodeToString(publicKey),
		EncryptedPrivateKey: string(hashedPassword), // In mock mode, storing hashed password here
		SupabaseUID:         "mock-" + walletID[:16],
		ZakatEnabled:        true,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	// Store the private key in a way we can retrieve it
	// In real mode this would be encrypted with user's password
	mockStorage.mu.Lock()
	mockStorage.Users[defaultUser.Email] = defaultUser
	// Store private key separately for wallet operations
	mockPrivateKeys[walletID] = hex.EncodeToString(privateKey)
	mockStorage.mu.Unlock()
}

// Mock private keys storage (only for no-database mode)
var mockPrivateKeys = make(map[string]string) // walletID -> privateKey (hex)
var mockPrivateKeysMu sync.RWMutex

// GetMockPrivateKey retrieves a private key for testing
func GetMockPrivateKey(walletID string) string {
	mockPrivateKeysMu.RLock()
	defer mockPrivateKeysMu.RUnlock()
	return mockPrivateKeys[walletID]
}

// FindUserByEmail finds a user by email in mock storage
func (m *MockStorage) FindUserByEmail(email string) (*User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	user, exists := m.Users[email]
	return user, exists
}

// FindUserByWalletID finds a user by wallet ID in mock storage
func (m *MockStorage) FindUserByWalletID(walletID string) (*User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, user := range m.Users {
		if user.WalletID == walletID {
			return user, true
		}
	}
	return nil, false
}

// CreateUser adds a new user to mock storage
func (m *MockStorage) CreateUser(user *User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// Check if email already exists
	if _, exists := m.Users[user.Email]; exists {
		return bcrypt.ErrMismatchedHashAndPassword // Reuse error for "already exists"
	}
	
	// Assign ID
	user.ID = uint(len(m.Users) + 1)
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	
	m.Users[user.Email] = user
	return nil
}
