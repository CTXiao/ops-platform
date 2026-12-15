package manifest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Capability struct {
	ID                   string         `json:"id"`
	Title                string         `json:"title"`
	Mode                 string         `json:"mode"`
	Progress             string         `json:"progress"`
	Backend              string         `json:"backend"`
	UI                   string         `json:"ui"`
	Commands             []string       `json:"commands"`
	Rules                []string       `json:"rules"`
	Applicability        map[string]any `json:"applicability"`
	RequiresConfirmation bool           `json:"requires_confirmation"`
}

type Node struct {
	SchemaVersion     string         `json:"schema_version"`
	ID                string         `json:"id"`
	Path              string         `json:"path"`
	Kind              string         `json:"kind"`
	Title             string         `json:"title"`
	Description       string         `json:"description"`
	Owner             string         `json:"owner"`
	Status            string         `json:"status"`
	Parent            *string        `json:"parent"`
	AllowedChildKinds []string       `json:"allowed_child_kinds"`
	Applicability     map[string]any `json:"applicability"`
	Capabilities      []Capability   `json:"capabilities"`
}

type Registry struct {
	Root         string
	Nodes        map[string]*Node
	Capabilities map[string]*Capability
}

// Load scans tree/**/manifest.json. It is deliberately permissive at load time;
// validate.py is the CI gate that enforces hierarchy and payload references.
func Load(root string) (*Registry, error) {
	registry := &Registry{
		Root:         root,
		Nodes:        make(map[string]*Node),
		Capabilities: make(map[string]*Capability),
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "manifest.json" {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var node Node
		if jsonErr := json.Unmarshal(raw, &node); jsonErr != nil {
			return fmt.Errorf("%s: %w", path, jsonErr)
		}
		if node.ID == "" {
			return fmt.Errorf("%s: manifest id is empty", path)
		}
		if _, exists := registry.Nodes[node.Path]; exists {
			return fmt.Errorf("%s: duplicate node path %q", path, node.Path)
		}
		copyNode := node
		registry.Nodes[node.Path] = &copyNode
		for i := range copyNode.Capabilities {
			capability := &copyNode.Capabilities[i]
			if capability.ID == "" {
				return fmt.Errorf("%s: capability id is empty", path)
			}
			if _, exists := registry.Capabilities[capability.ID]; exists {
				return fmt.Errorf("%s: duplicate capability id %q", path, capability.ID)
			}
			registry.Capabilities[capability.ID] = capability
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return registry, nil
}

func (r *Registry) CapabilityIDs() []string {
	ids := make([]string, 0, len(r.Capabilities))
	for id := range r.Capabilities {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (r *Registry) LookupCapability(id string) (*Capability, bool) {
	capability, ok := r.Capabilities[id]
	return capability, ok
}

func (r *Registry) Children(parent string) []*Node {
	children := make([]*Node, 0)
	for _, node := range r.Nodes {
		if node.Parent != nil && *node.Parent == parent {
			children = append(children, node)
		}
	}
	sort.Slice(children, func(i, j int) bool { return children[i].Path < children[j].Path })
	return children
}

// TrimRoot keeps paths deterministic in API output.
func (r *Registry) TrimRoot(path string) string {
	return strings.TrimPrefix(strings.TrimPrefix(path, r.Root), string(filepath.Separator))
}
