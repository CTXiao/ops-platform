// Package capabilities provides the thread-safe capability registry.
package capabilities

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	capapi "ops-platform/platform/core/api/capabilities"
)

// Registry stores capability handlers by global capability ID.
type Registry struct {
	mu       sync.RWMutex
	handlers map[string]capapi.Handler
}

func New() *Registry {
	return &Registry{handlers: make(map[string]capapi.Handler)}
}

// Register adds a handler; duplicate IDs and empty handlers are rejected.
func (r *Registry) Register(capabilityID string, handler capapi.Handler) error {
	capabilityID = strings.TrimSpace(capabilityID)
	if capabilityID == "" {
		return fmt.Errorf("capabilities: empty capability id")
	}
	if handler == nil {
		return fmt.Errorf("capabilities: nil handler for %q", capabilityID)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.handlers[capabilityID]; exists {
		return fmt.Errorf("capabilities: duplicate capability %q", capabilityID)
	}
	r.handlers[capabilityID] = handler
	return nil
}

// Lookup returns the handler for a capability ID; IDs are trimmed like Register.
func (r *Registry) Lookup(capabilityID string) (capapi.Handler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	handler, ok := r.handlers[strings.TrimSpace(capabilityID)]
	return handler, ok
}

// IDs returns all registered capability IDs in sorted order.
func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.handlers))
	for id := range r.handlers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
