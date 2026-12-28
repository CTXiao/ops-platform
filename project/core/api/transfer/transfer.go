// Package transfer defines the backend-owned, versioned project configuration migration package.
package transfer

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/api/storage"
)

const (
	Format            = "ops-platform.project-transfer"
	SchemaVersion     = "1.0"
	CipherName        = "AES-256-GCM"
	KDFName           = "PBKDF2-HMAC-SHA256"
	KDFIterations     = 120000
	MaxPackageBytes   = 16 << 20
	MaxRanges         = 5000
	MaxCredentials    = 1000
	MinPassphraseSize = 8
	MaxPassphraseSize = 1024
)

type ProjectInfo struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	Owner    string `json:"owner,omitempty"`
	Customer string `json:"customer,omitempty"`
}

type RangePayload struct {
	Key      string `json:"key"`
	Category string `json:"category"`
	CIDR     string `json:"cidr"`
}

type CredentialPayload struct {
	Key          string            `json:"key"`
	TypeID       string            `json:"type_id"`
	PublicFields map[string]string `json:"public_fields"`
	SecretFields map[string]string `json:"secret_fields"`
	RangeKeys    []string          `json:"range_keys"`
}

type Payload struct {
	SchemaVersion   string              `json:"schema_version"`
	PlatformVersion string              `json:"platform_version,omitempty"`
	ExportedAt      time.Time           `json:"exported_at"`
	Project         ProjectInfo         `json:"project"`
	Ranges          []RangePayload      `json:"ranges"`
	Credentials     []CredentialPayload `json:"credentials"`
}

type Envelope struct {
	Format        string `json:"format"`
	SchemaVersion string `json:"schema_version"`
	KDF           string `json:"kdf"`
	Iterations    int    `json:"iterations"`
	Salt          string `json:"salt"`
	Cipher        string `json:"cipher"`
	Nonce         string `json:"nonce"`
	Ciphertext    string `json:"ciphertext"`
}

var ErrProjectConflict = errors.New("project identity already exists")
var ErrPackageTooLarge = errors.New("transfer package exceeds limits")

type AuditEntry struct {
	Actor      string
	Action     string
	ObjectType string
	ObjectID   string
	Detail     string
	At         time.Time
}

type Commit struct {
	Overwrite         bool
	ExistingProjectID string
	Project           storage.Asset
	Ranges            []accessapi.Range
	Credentials       []accessapi.Credential
	Audit             AuditEntry
}

func ValidatePassphrase(passphrase string) error {
	if len([]rune(passphrase)) < MinPassphraseSize {
		return fmt.Errorf("passphrase must be at least %d characters", MinPassphraseSize)
	}
	if len(passphrase) > MaxPassphraseSize {
		return errors.New("passphrase is too long")
	}
	return nil
}

func pbkdf2Key(passphrase string, salt []byte, iterations, keyLen int) []byte {
	hashLen := sha256.Size
	blocks := (keyLen + hashLen - 1) / hashLen
	out := make([]byte, 0, blocks*hashLen)
	for block := 1; block <= blocks; block++ {
		mac := hmac.New(sha256.New, []byte(passphrase))
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, []byte(passphrase))
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

func associatedData(format, version, kdf string, iterations int, salt, cipherName, nonce string) []byte {
	return []byte(fmt.Sprintf("%s|%s|%s|%d|%s|%s|%s", format, version, kdf, iterations, salt, cipherName, nonce))
}

// Encrypt serializes and authenticates a payload using a passphrase-derived key.
func Encrypt(payload Payload, passphrase string) ([]byte, error) {
	if err := ValidatePassphrase(passphrase); err != nil {
		return nil, err
	}
	if payload.SchemaVersion == "" {
		payload.SchemaVersion = SchemaVersion
	}
	if payload.SchemaVersion != SchemaVersion {
		return nil, errors.New("unsupported transfer schema version")
	}
	if len(payload.Ranges) > MaxRanges || len(payload.Credentials) > MaxCredentials {
		return nil, ErrPackageTooLarge
	}
	plain, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	nonce := make([]byte, 12)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	key := pbkdf2Key(passphrase, salt, KDFIterations, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	saltText := base64.StdEncoding.EncodeToString(salt)
	nonceText := base64.StdEncoding.EncodeToString(nonce)
	aad := associatedData(Format, SchemaVersion, KDFName, KDFIterations, saltText, CipherName, nonceText)
	ciphertext := aead.Seal(nil, nonce, plain, aad)
	envelope := Envelope{Format: Format, SchemaVersion: SchemaVersion, KDF: KDFName, Iterations: KDFIterations, Salt: saltText, Cipher: CipherName, Nonce: nonceText, Ciphertext: base64.StdEncoding.EncodeToString(ciphertext)}
	out, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil { return nil, err }
	if len(out) > MaxPackageBytes { return nil, ErrPackageTooLarge }
	return out, nil
}

// Decrypt verifies the envelope and passphrase and returns the inner payload.
func Decrypt(data []byte, passphrase string) (Payload, error) {
	if len(data) == 0 || len(data) > MaxPackageBytes {
		return Payload{}, errors.New("invalid transfer package")
	}
	if err := ValidatePassphrase(passphrase); err != nil {
		return Payload{}, errors.New("invalid transfer package or passphrase")
	}
	var envelope Envelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return Payload{}, errors.New("invalid transfer package")
	}
	if envelope.Format != Format || envelope.SchemaVersion != SchemaVersion || envelope.KDF != KDFName || envelope.Cipher != CipherName || envelope.Iterations != KDFIterations {
		return Payload{}, errors.New("invalid transfer package")
	}
	salt, err := base64.StdEncoding.DecodeString(envelope.Salt)
	if err != nil || len(salt) != 16 {
		return Payload{}, errors.New("invalid transfer package")
	}
	nonce, err := base64.StdEncoding.DecodeString(envelope.Nonce)
	if err != nil || len(nonce) != 12 {
		return Payload{}, errors.New("invalid transfer package")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(envelope.Ciphertext)
	if err != nil || len(ciphertext) == 0 {
		return Payload{}, errors.New("invalid transfer package")
	}
	key := pbkdf2Key(passphrase, salt, envelope.Iterations, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return Payload{}, errors.New("invalid transfer package")
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return Payload{}, errors.New("invalid transfer package")
	}
	aad := associatedData(envelope.Format, envelope.SchemaVersion, envelope.KDF, envelope.Iterations, envelope.Salt, envelope.Cipher, envelope.Nonce)
	plain, err := aead.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return Payload{}, errors.New("invalid transfer package or passphrase")
	}
	var payload Payload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return Payload{}, errors.New("invalid transfer payload")
	}
	if payload.SchemaVersion != SchemaVersion || strings.TrimSpace(payload.Project.Name) == "" || strings.TrimSpace(payload.Project.Code) == "" {
		return Payload{}, errors.New("invalid transfer payload")
	}
	if len(payload.Ranges) > MaxRanges || len(payload.Credentials) > MaxCredentials {
		return Payload{}, errors.New("transfer payload exceeds limits")
	}
	return payload, nil
}
