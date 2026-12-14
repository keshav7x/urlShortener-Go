package service

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateID() (string, error) {
	b := make([]byte, 16) // 16 bytes = 32 hex characters
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
