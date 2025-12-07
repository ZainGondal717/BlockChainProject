package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"golang.org/x/crypto/ed25519"
	"golang.org/x/crypto/pbkdf2"
)

// GenerateKeyPair generates a new Ed25519 key pair
func GenerateKeyPair() (string, string, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate key pair: %w", err)
	}
	
	publicKeyHex := hex.EncodeToString(publicKey)
	privateKeyHex := hex.EncodeToString(privateKey)
	
	return publicKeyHex, privateKeyHex, nil
}

// GenerateWalletID generates a wallet ID from a public key (SHA-256 hash)
func GenerateWalletID(publicKeyHex string) string {
	hash := sha256.Sum256([]byte(publicKeyHex))
	return hex.EncodeToString(hash[:])
}

// SignMessage signs a message with a private key
func SignMessage(message, privateKeyHex string) (string, error) {
	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("invalid private key hex: %w", err)
	}
	
	if len(privateKeyBytes) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("invalid private key size: %d (expected %d)", 
			len(privateKeyBytes), ed25519.PrivateKeySize)
	}
	
	privateKey := ed25519.PrivateKey(privateKeyBytes)
	signature := ed25519.Sign(privateKey, []byte(message))
	
	return hex.EncodeToString(signature), nil
}

// VerifySignature verifies a signature for a message
func VerifySignature(message, signatureHex, publicKeyHex string) bool {
	publicKeyBytes, err := hex.DecodeString(publicKeyHex)
	if err != nil {
		return false
	}
	
	signatureBytes, err := hex.DecodeString(signatureHex)
	if err != nil {
		return false
	}
	
	if len(publicKeyBytes) != ed25519.PublicKeySize {
		return false
	}
	
	publicKey := ed25519.PublicKey(publicKeyBytes)
	return ed25519.Verify(publicKey, []byte(message), signatureBytes)
}

// GetPublicKeyFromPrivate derives the public key from a private key
func GetPublicKeyFromPrivate(privateKeyHex string) (string, error) {
	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("invalid private key hex: %w", err)
	}
	
	if len(privateKeyBytes) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("invalid private key size")
	}
	
	privateKey := ed25519.PrivateKey(privateKeyBytes)
	publicKey := privateKey.Public().(ed25519.PublicKey)
	
	return hex.EncodeToString(publicKey), nil
}

// EncryptPrivateKey encrypts a private key with a password using AES-256-GCM
func EncryptPrivateKey(privateKeyHex, password string) (string, error) {
	// Derive key from password using PBKDF2
	salt := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", err
	}
	
	key := pbkdf2.Key([]byte(password), salt, 100000, 32, sha256.New)
	
	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	
	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	
	// Generate nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	
	// Encrypt
	ciphertext := gcm.Seal(nonce, nonce, []byte(privateKeyHex), nil)
	
	// Combine salt and ciphertext
	combined := append(salt, ciphertext...)
	
	return hex.EncodeToString(combined), nil
}

// DecryptPrivateKey decrypts an encrypted private key
func DecryptPrivateKey(encryptedHex, password string) (string, error) {
	// Decode hex
	combined, err := hex.DecodeString(encryptedHex)
	if err != nil {
		return "", err
	}
	
	if len(combined) < 32 {
		return "", fmt.Errorf("invalid encrypted key")
	}
	
	// Extract salt and ciphertext
	salt := combined[:32]
	ciphertext := combined[32:]
	
	// Derive key from password
	key := pbkdf2.Key([]byte(password), salt, 100000, 32, sha256.New)
	
	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	
	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	
	// Extract nonce
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("invalid ciphertext")
	}
	
	nonce := ciphertext[:nonceSize]
	ciphertext = ciphertext[nonceSize:]
	
	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	
	return string(plaintext), nil
}
