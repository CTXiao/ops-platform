package access

import (
	"regexp"
	"sort"
	"strings"
	"time"
)

// Read-only verification status values stored in access_credential.readonly_status.
const (
	ReadonlyStatusUnverified  = "unverified"
	ReadonlyStatusUsable      = "readonly_usable"
	ReadonlyStatusDegraded    = "degraded"
	ReadonlyStatusUnavailable = "unavailable"
)

// Short aliases for the four read-only verification states.
const (
	ReadonlyUnverified  = ReadonlyStatusUnverified
	ReadonlyUsable      = ReadonlyStatusUsable
	ReadonlyDegraded    = ReadonlyStatusDegraded
	ReadonlyUnavailable = ReadonlyStatusUnavailable
)

// Failure categories reported by controlled read-only verification.
const (
	FailureCategoryAuthFailed            = "auth_failed"
	FailureCategoryPermissionDenied      = "permission_denied"
	FailureCategoryPasswordExpired       = "password_expired"
	FailureCategoryTransportIncompatible = "transport_incompatible"
	FailureCategoryTimeoutUnreachable    = "timeout_unreachable"
	FailureCategoryServerDefect          = "server_defect"
	FailureCategoryUnsupported           = "unsupported"
	FailureCategoryUnknown               = "unknown"
)

// Short aliases for failure categories.
const (
	FailureAuthFailed            = FailureCategoryAuthFailed
	FailurePermissionDenied      = FailureCategoryPermissionDenied
	FailurePasswordExpired       = FailureCategoryPasswordExpired
	FailureTransportIncompatible = FailureCategoryTransportIncompatible
	FailureTimeoutUnreachable    = FailureCategoryTimeoutUnreachable
	FailureServerDefect          = FailureCategoryServerDefect
	FailureUnsupported           = FailureCategoryUnsupported
	FailureUnknown               = FailureCategoryUnknown
)

// Permission level values reported for a credential/target binding.
const (
	PermissionLevelReadonly = "readonly"
	PermissionLevelOperator = "operator"
	PermissionLevelAdmin    = "admin"
	PermissionLevelUnknown  = "unknown"
)

// Short aliases for permission levels.
const (
	PermissionReadonly = PermissionLevelReadonly
	PermissionOperator = PermissionLevelOperator
	PermissionAdmin    = PermissionLevelAdmin
	PermissionUnknown  = PermissionLevelUnknown
)

// Derived expiry status values.
const (
	ExpiryStatusNotApplicable = "not_applicable"
	ExpiryStatusValid         = "valid"
	ExpiryStatusExpired       = "expired"
)

// Canonical auth protocol identifiers accepted in public metadata.
const (
	AuthProtocolUnknown             = "unknown"
	AuthProtocolNone                = "none"
	AuthProtocolPassword            = "password"
	AuthProtocolPublicKey           = "publickey"
	AuthProtocolPrivateKey          = "private_key"
	AuthProtocolKeyboardInteractive = "keyboard_interactive"
	AuthProtocolToken               = "token"
	AuthProtocolBearer              = "bearer"
	AuthProtocolBasic               = "basic"
	AuthProtocolDigest              = "digest"
	AuthProtocolNTLM                = "ntlm"
	AuthProtocolKerberos            = "kerberos"
	AuthProtocolCertificate         = "certificate"
	AuthProtocolOAuth2              = "oauth2"
	AuthProtocolOIDC                = "oidc"
	AuthProtocolSNMP                = "snmp"
	AuthProtocolSNMPv1              = "snmpv1"
	AuthProtocolSNMPv2c             = "snmpv2c"
	AuthProtocolSNMPv3              = "snmpv3"
	AuthProtocolSession             = "session"
	AuthProtocolCookie              = "cookie"
	AuthProtocolHMAC                = "hmac"
	AuthProtocolAPIKey              = "api_key"
	AuthProtocolAKSK                = "aksk"
)

// Canonical transport protocol identifiers accepted in public metadata.
const (
	TransportProtocolUnknown   = "unknown"
	TransportProtocolTCP       = "tcp"
	TransportProtocolUDP       = "udp"
	TransportProtocolTLS       = "tls"
	TransportProtocolSSL       = "ssl"
	TransportProtocolHTTP      = "http"
	TransportProtocolHTTPS     = "https"
	TransportProtocolSSH       = "ssh"
	TransportProtocolSSH2      = "ssh2"
	TransportProtocolIPMI      = "ipmi"
	TransportProtocolRMCP      = "rmcp"
	TransportProtocolRedfish   = "redfish"
	TransportProtocolSNMP      = "snmp"
	TransportProtocolTelnet    = "telnet"
	TransportProtocolWinRM     = "winrm"
	TransportProtocolRDP       = "rdp"
	TransportProtocolSMB       = "smb"
	TransportProtocolModbus    = "modbus_tcp"
	TransportProtocolFTP       = "ftp"
	TransportProtocolSFTP      = "sftp"
	TransportProtocolLDAP      = "ldap"
	TransportProtocolLDAPS     = "ldaps"
	TransportProtocolGRPC      = "grpc"
	TransportProtocolWebSocket = "websocket"
)

var failureCategoryOrder = []string{
	FailureCategoryAuthFailed,
	FailureCategoryPermissionDenied,
	FailureCategoryPasswordExpired,
	FailureCategoryTransportIncompatible,
	FailureCategoryTimeoutUnreachable,
	FailureCategoryServerDefect,
	FailureCategoryUnsupported,
	FailureCategoryUnknown,
}

var remediationByCategory = map[string]string{
	FailureCategoryAuthFailed:            "核对/重录凭据",
	FailureCategoryPermissionDenied:      "联系管理员授权",
	FailureCategoryPasswordExpired:       "更新口令",
	FailureCategoryTransportIncompatible: "核对协议/TLS/SSH 算法",
	FailureCategoryTimeoutUnreachable:    "核对网络/目标状态",
	FailureCategoryServerDefect:          "检查目标服务",
	FailureCategoryUnsupported:           "核对能力/版本",
	FailureCategoryUnknown:               "人工排查",
}

var authProtocolAliases = map[string]string{
	"unknown":              AuthProtocolUnknown,
	"none":                 AuthProtocolNone,
	"password":             AuthProtocolPassword,
	"publickey":            AuthProtocolPublicKey,
	"public-key":           AuthProtocolPublicKey,
	"public_key":           AuthProtocolPublicKey,
	"ssh_key":              AuthProtocolPublicKey,
	"ssh-key":              AuthProtocolPublicKey,
	"private_key":          AuthProtocolPrivateKey,
	"privatekey":           AuthProtocolPrivateKey,
	"private-key":          AuthProtocolPrivateKey,
	"keyboard_interactive": AuthProtocolKeyboardInteractive,
	"keyboard-interactive": AuthProtocolKeyboardInteractive,
	"keyboardinteractive":  AuthProtocolKeyboardInteractive,
	"challenge_response":   AuthProtocolKeyboardInteractive,
	"challenge-response":   AuthProtocolKeyboardInteractive,
	"token":                AuthProtocolToken,
	"bearer":               AuthProtocolBearer,
	"basic":                AuthProtocolBasic,
	"digest":               AuthProtocolDigest,
	"ntlm":                 AuthProtocolNTLM,
	"kerberos":             AuthProtocolKerberos,
	"certificate":          AuthProtocolCertificate,
	"client_certificate":   AuthProtocolCertificate,
	"client-certificate":   AuthProtocolCertificate,
	"oauth2":               AuthProtocolOAuth2,
	"oidc":                 AuthProtocolOIDC,
	"snmp":                 AuthProtocolSNMP,
	"snmpv1":               AuthProtocolSNMPv1,
	"snmpv2c":              AuthProtocolSNMPv2c,
	"snmpv3":               AuthProtocolSNMPv3,
	"session":              AuthProtocolSession,
	"cookie":               AuthProtocolCookie,
	"hmac":                 AuthProtocolHMAC,
	"api_key":              AuthProtocolAPIKey,
	"api-key":              AuthProtocolAPIKey,
	"apikey":               AuthProtocolAPIKey,
	"aksk":                 AuthProtocolAKSK,
	"appkey":               AuthProtocolAPIKey,
}

var transportProtocolAliases = map[string]string{
	"unknown":    TransportProtocolUnknown,
	"tcp":        TransportProtocolTCP,
	"udp":        TransportProtocolUDP,
	"tls":        TransportProtocolTLS,
	"ssl":        TransportProtocolSSL,
	"http":       TransportProtocolHTTP,
	"https":      TransportProtocolHTTPS,
	"ssh":        TransportProtocolSSH,
	"ssh2":       TransportProtocolSSH2,
	"ipmi":       TransportProtocolIPMI,
	"rmcp":       TransportProtocolRMCP,
	"rmcp+":      TransportProtocolRMCP,
	"rmcp_plus":  TransportProtocolRMCP,
	"redfish":    TransportProtocolRedfish,
	"snmp":       TransportProtocolSNMP,
	"telnet":     TransportProtocolTelnet,
	"winrm":      TransportProtocolWinRM,
	"rdp":        TransportProtocolRDP,
	"smb":        TransportProtocolSMB,
	"modbus_tcp": TransportProtocolModbus,
	"modbus":     TransportProtocolModbus,
	"ftp":        TransportProtocolFTP,
	"sftp":       TransportProtocolSFTP,
	"ldap":       TransportProtocolLDAP,
	"ldaps":      TransportProtocolLDAPS,
	"grpc":       TransportProtocolGRPC,
	"websocket":  TransportProtocolWebSocket,
	"ws":         TransportProtocolWebSocket,
	"wss":        TransportProtocolWebSocket,
}

var (
	applicabilityPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.:-]{0,127}$`)
	limitationPattern    = regexp.MustCompile(`^[a-z][a-z0-9_.:-]{0,63}$`)
)

const (
	maxApplicabilityEntries = 64
	maxLimitationEntries    = 32
)

// FailureCategories returns the fixed failure category enumeration in rule order.
func FailureCategories() []string {
	out := make([]string, len(failureCategoryOrder))
	copy(out, failureCategoryOrder)
	return out
}

// IsValidFailureCategory reports whether category is one of the fixed failure classifications.
func IsValidFailureCategory(category string) bool {
	_, ok := remediationByCategory[category]
	return ok
}

// IsValidReadonlyStatus reports whether status is one of the four read-only verification states.
func IsValidReadonlyStatus(status string) bool {
	switch status {
	case ReadonlyStatusUnverified, ReadonlyStatusUsable, ReadonlyStatusDegraded, ReadonlyStatusUnavailable:
		return true
	default:
		return false
	}
}

// IsValidPermissionLevel reports whether level is one of the public permission levels.
func IsValidPermissionLevel(level string) bool {
	switch level {
	case PermissionLevelReadonly, PermissionLevelOperator, PermissionLevelAdmin, PermissionLevelUnknown:
		return true
	default:
		return false
	}
}

// AutoRetryAllowedFor derives the policy hint: only timeout/unreachable may be retried later by a limited manual or planned action.
func AutoRetryAllowedFor(category string) bool {
	return strings.TrimSpace(category) == FailureCategoryTimeoutUnreachable
}

// RemediationFor returns the fixed human handling hint for a failure category.
func RemediationFor(category string) string {
	return remediationByCategory[strings.TrimSpace(category)]
}

// ExpiryStatusAt derives expiry_status from server time. A nil expiry is not_applicable.
func ExpiryStatusAt(expiresAt *time.Time, now time.Time) string {
	if expiresAt == nil {
		return ExpiryStatusNotApplicable
	}
	if expiresAt.After(now) {
		return ExpiryStatusValid
	}
	return ExpiryStatusExpired
}

// EffectiveReadonlyStatus returns the publicly visible status. Invalid stored values fail closed to unverified and an expired lease always projects as unavailable.
func EffectiveReadonlyStatus(status string, expiresAt *time.Time, now time.Time) string {
	if !IsValidReadonlyStatus(status) {
		status = ReadonlyStatusUnverified
	}
	if ExpiryStatusAt(expiresAt, now) == ExpiryStatusExpired {
		return ReadonlyStatusUnavailable
	}
	return status
}

// NormalizeAuthProtocol returns the canonical auth protocol identifier. Unknown or arbitrary input is rejected.
func NormalizeAuthProtocol(value string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(value))
	if key == "" {
		return "", false
	}
	canonical, ok := authProtocolAliases[key]
	return canonical, ok
}

// NormalizeTransportProtocol returns the canonical transport protocol identifier. Unknown or arbitrary input is rejected.
func NormalizeTransportProtocol(value string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(value))
	if key == "" {
		return "", false
	}
	canonical, ok := transportProtocolAliases[key]
	return canonical, ok
}

// IsValidAuthProtocol reports whether value is a recognized auth protocol identifier.
func IsValidAuthProtocol(value string) bool {
	_, ok := NormalizeAuthProtocol(value)
	return ok
}

// IsValidTransportProtocol reports whether value is a recognized transport protocol identifier.
func IsValidTransportProtocol(value string) bool {
	_, ok := NormalizeTransportProtocol(value)
	return ok
}

func normalizeOptionalAuthProtocol(value string) (string, bool) {
	if strings.TrimSpace(value) == "" {
		return "", true
	}
	return NormalizeAuthProtocol(value)
}

func normalizeOptionalTransportProtocol(value string) (string, bool) {
	if strings.TrimSpace(value) == "" {
		return "", true
	}
	return NormalizeTransportProtocol(value)
}

func normalizePermissionForWrite(value string) (string, bool) {
	level := strings.ToLower(strings.TrimSpace(value))
	if level == "" {
		return PermissionLevelUnknown, true
	}
	if !IsValidPermissionLevel(level) {
		return "", false
	}
	return level, true
}

func normalizePermissionForView(value string) string {
	level := strings.ToLower(strings.TrimSpace(value))
	if IsValidPermissionLevel(level) {
		return level
	}
	return PermissionLevelUnknown
}

func normalizeFailureForView(value string) string {
	category := strings.TrimSpace(value)
	if category == "" {
		return ""
	}
	if IsValidFailureCategory(category) {
		return category
	}
	return FailureCategoryUnknown
}

func normalizeProtocolForView(value string, transport bool) string {
	var canonical string
	var ok bool
	if transport {
		canonical, ok = NormalizeTransportProtocol(value)
	} else {
		canonical, ok = NormalizeAuthProtocol(value)
	}
	if !ok {
		return ""
	}
	return canonical
}

func normalizeApplicability(values []string) ([]string, bool) {
	if len(values) > maxApplicabilityEntries {
		return nil, false
	}
	out := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, raw := range values {
		code := strings.ToLower(strings.TrimSpace(raw))
		if code == "" || !applicabilityPattern.MatchString(code) || strings.HasPrefix(code, "project:") {
			return nil, false
		}
		if seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	sort.Strings(out)
	return out, true
}

func normalizeLimitations(values []string) ([]string, bool) {
	if len(values) > maxLimitationEntries {
		return nil, false
	}
	out := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, raw := range values {
		code := strings.ToLower(strings.TrimSpace(raw))
		if code == "" || !limitationPattern.MatchString(code) {
			return nil, false
		}
		if seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	sort.Strings(out)
	return out, true
}

func safePublicCodes(values []string, limitation bool) []string {
	pattern := applicabilityPattern
	maxEntries := maxApplicabilityEntries
	if limitation {
		pattern = limitationPattern
		maxEntries = maxLimitationEntries
	}
	out := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, raw := range values {
		if len(out) >= maxEntries {
			break
		}
		code := strings.ToLower(strings.TrimSpace(raw))
		if code == "" || !pattern.MatchString(code) {
			continue
		}
		if !limitation && strings.HasPrefix(code, "project:") {
			continue
		}
		if seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

func readonlyStatusForVerification(success bool, limitations []string) string {
	if !success {
		return ReadonlyStatusUnavailable
	}
	if len(limitations) > 0 {
		return ReadonlyStatusDegraded
	}
	return ReadonlyStatusUsable
}

func cloneSourceRef(source SourceRef) SourceRef {
	out := source
	out.ModulePath = append([]string{}, source.ModulePath...)
	return out
}

func cloneStrings(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	out := make([]string, len(values))
	copy(out, values)
	return out
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copyValue := *value
	return &copyValue
}
