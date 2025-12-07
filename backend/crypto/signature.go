package crypto

// Signature.go provides additional signature utilities

// SignatureData represents structured data for signing
type SignatureData struct {
	Sender    string
	Receiver  string
	Amount    uint64
	Timestamp int64
	Note      string
}

// ValidateKeyPair validates that a public key matches a private key
func ValidateKeyPair(publicKeyHex, privateKeyHex string) bool {
	derivedPublicKey, err := GetPublicKeyFromPrivate(privateKeyHex)
	if err != nil {
		return false
	}
	return derivedPublicKey == publicKeyHex
}
