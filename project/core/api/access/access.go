// Package access defines project-scoped target-side access configuration contracts.
package access

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"
)

// Origin values describe how a target-side credential entered the platform.
const (
	OriginManual     = "manual"
	OriginDiscovered = "discovered"
)

// RangeType is one backend-owned network range category.
type RangeType struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// RangeTypes returns the four canonical range categories in display order.
func RangeTypes() []RangeType {
	return []RangeType{
		{ID: "ipmi", Title: "IPMI"},
		{ID: "network_device", Title: "网络设备"},
		{ID: "physical_os", Title: "物理机 OS"},
		{ID: "virtual_os", Title: "虚拟机 OS"},
	}
}

// FieldDecl declares one credential field; Secret fields are encrypted at rest.
type FieldDecl struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Secret   bool   `json:"secret"`
	Required bool   `json:"required"`
}

// CredentialType declares one target-side credential shape owned by a module.
type CredentialType struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description,omitempty"`
	ModuleID    string      `json:"module_id"`
	ModulePath  []string    `json:"module_path"`
	Version     string      `json:"version"`
	Fields      []FieldDecl `json:"fields"`
}

// SourceRef is a backend-issued link to the module/capability that produced a record.
type SourceRef struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	ModuleID     string   `json:"module_id"`
	ModulePath   []string `json:"module_path"`
	CapabilityID string   `json:"capability_id,omitempty"`
	FunctionID   string   `json:"function_id,omitempty"`
	Version      string   `json:"version"`
}

// Catalog is the registry-projected list of types and sources shown by the UI.
type Catalog struct {
	RangeTypes      []RangeType      `json:"range_types"`
	CredentialTypes []CredentialType `json:"credential_types"`
	Sources         []SourceRef      `json:"sources"`
	Collectors      []CollectorDecl  `json:"collectors"`
}

// CollectorDecl is an automatic onboarding collector declared by a module.
type CollectorDecl struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	FunctionID      string    `json:"function_id"`
	RangeTypes      []string  `json:"range_types"`
	CredentialTypes []string  `json:"credential_types"`
	Automatic       bool      `json:"automatic"`
	Exclusive       bool      `json:"exclusive,omitempty"`
	Confirm         bool      `json:"confirm,omitempty"`
	Source          SourceRef `json:"source"`
}

// Credential is the private representation handed to the cipher boundary only.
type Credential struct {
	ID                 string            `json:"id"`
	ProjectID          string            `json:"project_id"`
	Name               string            `json:"name"`
	TypeID             string            `json:"type_id"`
	PublicFields       map[string]string `json:"public_fields"`
	Ciphertext         []byte            `json:"-"`
	RangeIDs           []string          `json:"range_ids"`
	Source             SourceRef         `json:"source"`
	Origin             string            `json:"origin"`
	Reusable           bool              `json:"reusable"`
	Validated          bool              `json:"validated"`
	MaterialRevision   int               `json:"material_revision"`
	ExpiresAt          *time.Time        `json:"expires_at,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	AuthProtocol       string            `json:"auth_protocol"`
	TransportProtocol  string            `json:"transport_protocol"`
	PermissionLevel    string            `json:"permission_level"`
	Applicability      []string          `json:"applicability"`
	ReadonlyStatus     string            `json:"readonly_status"`
	LastVerifiedAt     *time.Time        `json:"last_verified_at"`
	FailureCategory    string            `json:"failure_category"`
	VerificationSource SourceRef         `json:"verification_source"`
	Limitations        []string          `json:"limitations"`
	ExpiryStatus       string            `json:"expiry_status,omitempty"`
	AutoRetryAllowed   bool              `json:"auto_retry_allowed,omitempty"`
}

// CredentialView is safe to return over the API: it never contains secret values.
type CredentialView struct {
	ID                 string            `json:"id"`
	ProjectID          string            `json:"project_id"`
	Name               string            `json:"-"`
	TypeID             string            `json:"type_id"`
	PublicFields       map[string]string `json:"public_fields"`
	SecretFields       []string          `json:"secret_fields"`
	HasSecret          bool              `json:"has_secret"`
	RangeIDs           []string          `json:"range_ids"`
	Source             SourceRef         `json:"source"`
	Origin             string            `json:"origin"`
	Reusable           bool              `json:"reusable"`
	Validated          bool              `json:"validated"`
	MaterialRevision   int               `json:"material_revision"`
	ExpiresAt          *time.Time        `json:"expires_at,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	AuthProtocol       string            `json:"auth_protocol"`
	TransportProtocol  string            `json:"transport_protocol"`
	PermissionLevel    string            `json:"permission_level"`
	Applicability      []string          `json:"applicability"`
	ReadonlyStatus     string            `json:"readonly_status"`
	LastVerifiedAt     *time.Time        `json:"last_verified_at"`
	FailureCategory    string            `json:"failure_category"`
	VerificationSource SourceRef         `json:"verification_source"`
	Limitations        []string          `json:"limitations"`
	ExpiryStatus       string            `json:"expiry_status"`
	AutoRetryAllowed   bool              `json:"auto_retry_allowed"`
	Remediation        string            `json:"remediation"`
}

// Range is one normalized typed IPv4 host or CIDR.
type Range struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id"`
	Category     string    `json:"category"`
	CIDR         string    `json:"cidr"`
	PrefixLen    int       `json:"prefix_len"`
	AddressCount int64     `json:"address_count"`
	Source       SourceRef `json:"source"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// RangeInput is the raw multi-token text for one category.
type RangeInput struct {
	Category string `json:"category"`
	Input    string `json:"input"`
}

// RangeError locates one invalid token without returning other raw context.
type RangeError struct {
	Index   int    `json:"index"`
	Token   string `json:"token"`
	Message string `json:"message"`
}

// ParseError reports all invalid tokens in a batch.
type ParseError struct {
	Category string
	Errors   []RangeError
}

func (e *ParseError) Error() string {
	if len(e.Errors) == 0 {
		return "invalid network range"
	}
	first := e.Errors[0]
	return fmt.Sprintf("invalid %s range token %q at %d: %s", e.Category, first.Token, first.Index+1, first.Message)
}

// CredentialInput is a manual credential creation/update request.
// The internal unique name is generated by the backend and never accepted from clients.
type CredentialInput struct {
	TypeID   string            `json:"type_id"`
	Fields   map[string]string `json:"fields"`
	RangeIDs []string          `json:"range_ids"`
}

// DiscoveredInput is submitted by a capability through the trusted secret sink.
type DiscoveredInput struct {
	Name      string            `json:"name"`
	TypeID    string            `json:"type_id"`
	Fields    map[string]string `json:"fields"`
	RangeIDs  []string          `json:"range_ids"`
	Reusable  bool              `json:"reusable"`
	Validated bool              `json:"validated"`
	ExpiresAt *time.Time        `json:"expires_at,omitempty"`
}

// Cipher is the AEAD boundary implemented by secretbox.Box.
type Cipher interface {
	Encrypt([]byte) ([]byte, error)
	Decrypt([]byte) ([]byte, error)
}

// Repository persists target-side access configuration.
type Repository interface {
	ListCredentials(ctx context.Context, projectID string) ([]Credential, error)
	GetCredential(ctx context.Context, projectID, id string) (*Credential, error)
	UpsertCredential(ctx context.Context, value Credential) error
	DeleteCredential(ctx context.Context, projectID, id string) error
	ListRanges(ctx context.Context, projectID string) ([]Range, error)
	ReplaceRanges(ctx context.Context, projectID string, items []Range) error
	SaveOnboardingPlan(ctx context.Context, runID, projectID string, payload []byte) error
	GetOnboardingPlan(ctx context.Context, runID, projectID string) ([]byte, error)
}

// ErrNotFound is returned when a project-scoped access record is absent.
var ErrNotFound = errors.New("access record not found")

// ErrConflict is returned when verification metadata is written against a stale credential revision.
var ErrConflict = errors.New("access record changed concurrently")

// SplitRangeTokens splits the single pasted input on mixed permitted delimiters.
func SplitRangeTokens(raw string) []string {
	return strings.FieldsFunc(raw, func(r rune) bool {
		switch r {
		case ',', '，', '、', '|', '｜', ';', '；', ' ', '\t', '\r', '\n', '\v', '\f':
			return true
		default:
			return false
		}
	})
}

// ParseRangeText parses IPv4 hosts/CIDRs. Bare IPv4 means /32; ranges and IPv6 are rejected.
func ParseRangeText(category, raw string) ([]Range, []RangeError) {
	seen := map[string]bool{}
	out := make([]Range, 0)
	errorsOut := make([]RangeError, 0)
	for index, token := range SplitRangeTokens(raw) {
		network, prefix, err := parseIPv4Token(token)
		if err != nil {
			errorsOut = append(errorsOut, RangeError{Index: index, Token: token, Message: err.Error()})
			continue
		}
		cidr := fmt.Sprintf("%s/%d", network.String(), prefix)
		if seen[cidr] {
			continue
		}
		seen[cidr] = true
		count := int64(1)
		if prefix < 32 {
			count = int64(1) << uint(32-prefix)
		}
		out = append(out, Range{ID: RangeID("", category, cidr), Category: category, CIDR: cidr, PrefixLen: prefix, AddressCount: count})
	}
	return out, errorsOut
}

func parseIPv4Token(token string) (net.IP, int, error) {
	if strings.Contains(token, "-") || strings.Contains(token, ":") {
		return nil, 0, errors.New("only IPv4 hosts or CIDR are supported")
	}
	if strings.Contains(token, "/") {
		ip, network, err := net.ParseCIDR(token)
		if err != nil || ip.To4() == nil || network.IP.To4() == nil {
			return nil, 0, errors.New("invalid IPv4 CIDR")
		}
		ones, bits := network.Mask.Size()
		if bits != 32 {
			return nil, 0, errors.New("only IPv4 CIDR are supported")
		}
		return network.IP.To4(), ones, nil
	}
	ip := net.ParseIP(token)
	if ip == nil || ip.To4() == nil {
		return nil, 0, errors.New("invalid IPv4 address")
	}
	return ip.To4(), 32, nil
}

// RangeID derives the stable id for a project/category/cidr tuple.
func RangeID(projectID, category, cidr string) string {
	sum := sha256.Sum256([]byte("access-range|" + projectID + "|" + category + "|" + cidr))
	return "rng-" + hex.EncodeToString(sum[:8])
}

// SortRanges orders ranges by backend category order then CIDR.
func SortRanges(items []Range) {
	order := map[string]int{}
	for i, item := range RangeTypes() {
		order[item.ID] = i
	}
	sort.Slice(items, func(i, j int) bool {
		if order[items[i].Category] != order[items[j].Category] {
			return order[items[i].Category] < order[items[j].Category]
		}
		return items[i].CIDR < items[j].CIDR
	})
}

// IsValidCategory reports whether category is one of the four backend categories.
func IsValidCategory(category string) bool {
	for _, item := range RangeTypes() {
		if item.ID == category {
			return true
		}
	}
	return false
}
