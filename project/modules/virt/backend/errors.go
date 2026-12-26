package backend

import "errors"

// Sentinel causes exposed through VirtError.Unwrap so callers can classify
// fatal engine-level failures with errors.Is.
var (
	ErrTargetBindingRequired = errors.New("virt: server-bound read-only target runner required")
	ErrCredentialRequired    = errors.New("virt: bound read-only credential required")
	ErrCredentialMismatch    = errors.New("virt: credential scope mismatch")
)

// VirtError is a classified, sanitized fatal failure. Its message never embeds
// raw command output, host identifiers, credentials or resolver errors.
type VirtError struct {
	Code  string
	cause error
}

func (e *VirtError) Error() string { return "virt inventory: " + e.Code }

// Unwrap exposes only fixed sentinel/context causes to errors.Is/As.
func (e *VirtError) Unwrap() error { return e.cause }
