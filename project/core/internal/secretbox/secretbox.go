// Package secretbox provides the platform-owned AEAD used for target-side credentials.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Box encrypts and decrypts small credential payloads with AES-256-GCM.
type Box struct {
	aead cipher.AEAD
}

// New creates a Box from exactly 32 key bytes.
func New(key []byte) (*Box, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("access master key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// FromText parses a base64 or hex encoded 32-byte key.
func FromText(value string) (*Box, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, errors.New("access master key is empty")
	}
	if raw, err := base64.StdEncoding.DecodeString(value); err == nil && len(raw) == 32 {
		return New(raw)
	}
	if raw, err := hex.DecodeString(value); err == nil && len(raw) == 32 {
		return New(raw)
	}
	return nil, errors.New("access master key must be base64 or hex encoded 32 bytes")
}

// Encrypt returns nonce || ciphertext. A fresh random nonce is used per call.
func (b *Box) Encrypt(plaintext []byte) ([]byte, error) {
	if b == nil || b.aead == nil {
		return nil, errors.New("access cipher is not configured")
	}
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return b.aead.Seal(nonce, nonce, plaintext, []byte("ops-platform/access-credential/v1")), nil
}

// Decrypt opens a value produced by Encrypt.
func (b *Box) Decrypt(value []byte) ([]byte, error) {
	if b == nil || b.aead == nil {
		return nil, errors.New("access cipher is not configured")
	}
	size := b.aead.NonceSize()
	if len(value) < size+b.aead.Overhead() {
		return nil, errors.New("encrypted credential is malformed")
	}
	plaintext, err := b.aead.Open(nil, value[:size], value[size:], []byte("ops-platform/access-credential/v1"))
	if err != nil {
		return nil, errors.New("encrypted credential cannot be decrypted")
	}
	return plaintext, nil
}

// Load resolves the master key from OPS_ACCESS_KEY or an existing independent
// key file. Missing keys fail closed; use CreateKeyFile explicitly to initialize.
func Load(path string, getenv func(string) string) (*Box, error) {
	if getenv != nil {
		if value := strings.TrimSpace(getenv("OPS_ACCESS_KEY")); value != "" {
			return FromText(value)
		}
	}
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("access master key path is required")
	}
	if runtime.GOOS == "windows" {
		return nil, errors.New("file-based access master key is not supported on Windows; set OPS_ACCESS_KEY")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("access master key not found at %s; run access-init or set OPS_ACCESS_KEY", path)
		}
		return nil, err
	}
	info, statErr := os.Stat(path)
	if statErr != nil {
		return nil, statErr
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("access master key %s permissions must be 0600, got %o", path, info.Mode().Perm())
	}
	return FromText(string(raw))
}

// CreateKeyFile initializes a new 0600 master key file and refuses to overwrite.
func CreateKeyFile(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("access master key path is required")
	}
	if runtime.GOOS == "windows" {
		return errors.New("file-based access master key is not supported on Windows; set OPS_ACCESS_KEY")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return err
	}
	encoded := base64.StdEncoding.EncodeToString(key)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("access master key already exists at %s", path)
		}
		return err
	}
	defer func() { _ = file.Close() }()
	if _, err := file.WriteString(encoded + "\n"); err != nil {
		return err
	}
	return file.Sync()
}
