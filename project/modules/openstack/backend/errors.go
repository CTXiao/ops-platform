package backend

import (
	"errors"
)

// Sentinel causes exposed through InventoryError.Unwrap so callers can
// classify fatal engine-level failures with errors.Is.
var (
	ErrCredentialRequired = errors.New("openstack: bound read-only credential required")
	ErrCredentialMismatch = errors.New("openstack: credential scope mismatch")
	ErrUnauthorized       = errors.New("openstack: unauthorized")
	ErrForbidden          = errors.New("openstack: forbidden")
	ErrUnavailable        = errors.New("openstack: upstream unavailable")
	ErrUnsupported        = errors.New("openstack: upstream unsupported")
)

// InventoryError is a classified, sanitized fatal failure. Its message never
// embeds endpoint URLs, tokens, project identifiers or raw transport errors.
type InventoryError struct {
	Code  string
	cause error
}

func (e *InventoryError) Error() string { return "openstack inventory: " + e.Code }

// Unwrap exposes only fixed sentinel/context causes to errors.Is/As.
func (e *InventoryError) Unwrap() error { return e.cause }
