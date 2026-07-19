package service

import (
	"encoding/base64"
	"testing"
)

func TestAIConfigCipherRoundTripAndAAD(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	cipher, err := NewAIConfigCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, nonce, err := cipher.Encrypt("sk-secret-value", []byte("credential:openai"))
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := cipher.Decrypt(ciphertext, nonce, []byte("credential:openai"))
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "sk-secret-value" {
		t.Fatalf("unexpected plaintext %q", plaintext)
	}
	if _, err := cipher.Decrypt(ciphertext, nonce, []byte("credential:gemini")); err == nil {
		t.Fatal("expected AAD mismatch to fail")
	}
}

func TestAIConfigCipherRejectsWrongKeyLength(t *testing.T) {
	if _, err := NewAIConfigCipher(base64.StdEncoding.EncodeToString([]byte("too-short"))); err == nil {
		t.Fatal("expected invalid key length")
	}
}
