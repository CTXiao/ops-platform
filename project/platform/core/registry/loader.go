package registry

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type DimensionRef struct {
	Path     string `json:"path"`
	Manifest string `json:"manifest"`
}

type Feature struct {
	ID                   string   `json:"id"`
	Title                string   `json:"title"`
	Mode                 string   `json:"mode"`
	Progress             string   `json:"progress"`
	Dimensions           []string `json:"dimensions"`
	RequiresConfirmation bool     `json:"requires_confirmation"`
	Workflow             string   `json:"workflow"`
}

type Node struct {
	SchemaVersion     string                  `json:"schema_version"`
	ID                string                  `json:"id"`
	Path              string                  `json:"path"`
	Kind              string                  `json:"kind"`
	Title             string                  `json:"title"`
	Description       string                  `json:"description"`
	Owner             string                  `json:"owner"`
	Status            string                  `json:"status"`
	Parent            *string                 `json:"parent"`
	Entity            map[string]any          `json:"entity"`
	AllowedChildKinds []string                `json:"allowed_child_kinds"`
	Dimensions        map[string]DimensionRef `json:"dimensions"`
	Features          []Feature               `json:"features"`
	Checks            []map[string]any        `json:"checks"`
	Workflow          string                  `json:"workflow"`
}

type Registry struct {
	Root         string
	Nodes        map[string]*Node
	Capabilities map[string]*Feature
}

// Load scans platform/**/00_manifest.json and indexes features by canonical ID.
func Load(root string) (*Registry, error) {
	registry := &Registry{
		Root:         root,
		Nodes:        make(map[string]*Node),
		Capabilities: make(map[string]*Feature),
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "00_manifest.json" {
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
		for i := range copyNode.Features {
			feature := &copyNode.Features[i]
			if feature.ID == "" {
				return fmt.Errorf("%s: feature id is empty", path)
			}
			if _, exists := registry.Capabilities[feature.ID]; exists {
				return fmt.Errorf("%s: duplicate feature id %q", path, feature.ID)
			}
			registry.Capabilities[feature.ID] = feature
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

func (r *Registry) LookupCapability(id string) (*Feature, bool) {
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

func (r *Registry) TrimRoot(path string) string {
	return strings.TrimPrefix(strings.TrimPrefix(path, r.Root), string(filepath.Separator))
}
