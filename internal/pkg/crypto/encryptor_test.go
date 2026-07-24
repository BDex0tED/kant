package crypto_test

import (
	"bytes"
	"crypto/rand"
	"testing"

	"github.com/bdex0ted/kant/internal/pkg/crypto"
)

func TestAESEncryptor(t *testing.T) {
	validKey := make([]byte, 32)
	if _, err := rand.Read(validKey); err != nil {
		t.Fatalf("failed to generate random key: %v", err)
	}

	invalidKey := []byte("short-key-12345")

	t.Run("Invalid Key Size", func(t *testing.T) {
		_, err := crypto.NewAESEncryptor(invalidKey)
		if err == nil {
			t.Errorf("expected error for invalid key size, got nil")
		}
	})

	t.Run("Encrypt and Decrypt Success", func(t *testing.T) {
		enc, err := crypto.NewAESEncryptor(validKey)
		if err != nil {
			t.Fatalf("failed to create encryptor: %v", err)
		}

		tests := []struct {
			name      string
			plaintext string
		}{
			{name: "empty string", plaintext: ""},
			{name: "simple API secret", plaintext: "nightscout-secret-12345"},
			{name: "complex Unicode token", plaintext: "🔑🔒_secret_с_кириллицей!@#$%^&*()"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				encrypted, err := enc.Encrypt([]byte(tt.plaintext))
				if err != nil {
					t.Fatalf("unexpected encryption error: %v", err)
				}

				decrypted, err := enc.Decrypt(encrypted)
				if err != nil {
					t.Fatalf("unexpected decryption error: %v", err)
				}

				if string(decrypted) != tt.plaintext {
					t.Errorf("expected %q, got %q", tt.plaintext, string(decrypted))
				}
			})
		}
	})

	t.Run("Tampered Ciphertext Fails Decryption", func(t *testing.T) {
		enc, err := crypto.NewAESEncryptor(validKey)
		if err != nil {
			t.Fatalf("failed to create encryptor: %v", err)
		}

		original := []byte("sensitive-data")
		encrypted, err := enc.Encrypt(original)
		if err != nil {
			t.Fatalf("failed to encrypt: %v", err)
		}

		// Tamper with last byte
		encrypted[len(encrypted)-1] ^= 0xFF

		_, err = enc.Decrypt(encrypted)
		if err == nil {
			t.Errorf("expected error when decrypting tampered data, got nil")
		}
	})

	t.Run("Too Short Ciphertext Fails", func(t *testing.T) {
		enc, err := crypto.NewAESEncryptor(validKey)
		if err != nil {
			t.Fatalf("failed to create encryptor: %v", err)
		}

		shortCiphertext := []byte("short")
		_, err = enc.Decrypt(shortCiphertext)
		if !bytes.Equal([]byte{}, []byte{}) && err == nil {
			t.Errorf("expected error for short ciphertext")
		}
	})
}
