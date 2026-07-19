package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

type aesGCMCipher struct {
	aead cipher.AEAD
}

func NewAIConfigCipher(base64Key string) (*aesGCMCipher, error) {
	key, err := base64.StdEncoding.DecodeString(base64Key)
	if err != nil {
		return nil, fmt.Errorf("decode AI config encryption key: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("AI config encryption key must decode to 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AI config cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create AI config GCM: %w", err)
	}
	return &aesGCMCipher{aead: aead}, nil
}

func (c *aesGCMCipher) Encrypt(plaintext string, associatedData []byte) ([]byte, []byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, fmt.Errorf("generate encryption nonce: %w", err)
	}
	return c.aead.Seal(nil, nonce, []byte(plaintext), associatedData), nonce, nil
}

func (c *aesGCMCipher) Decrypt(ciphertext, nonce, associatedData []byte) (string, error) {
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, associatedData)
	if err != nil {
		return "", fmt.Errorf("decrypt AI credential: %w", err)
	}
	return string(plaintext), nil
}
