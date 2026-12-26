package backend

import (
	"crypto/sha256"
	"encoding/hex"
)

// refForHash returns an opaque, deterministic reference derived from a domain
// separator and keyed material. Only the prefix and digest are emitted.
func refForHash(kind, value string) string {
	sum := sha256.Sum256([]byte("ops-platform/virt-readonly/v1" + "\x00" + kind + "\x00" + value))
	return kind + ":" + hex.EncodeToString(sum[:12])
}

func intPtr(v int) *int       { return &v }
func int64Ptr(v int64) *int64 { return &v }
func boolPtr(v bool) *bool    { return &v }
