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
	Path  string `json:"path"`
	Entry string `json:"entry"`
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

// ObjectTypeRef is one declared managed object kind.
type ObjectTypeMatch struct {
	Signals []string `json:"signals"`
}

type ObjectTypeRef struct {
	Name          string           `json:"name"`
	DisplayName   string           `json:"display_name"`
	Identity      string           `json:"identity"`
	Category      string           `json:"category"`
	CategoryTitle string           `json:"category_title"`
	CategoryOrder int              `json:"category_order"`
	ModuleID      string           `json:"module_id"`
	Match         *ObjectTypeMatch `json:"match,omitempty"`
}

// RelationRef is one declared edge between object types.
type RelationRef struct {
	SourceType  string `json:"source_type"`
	TargetType  string `json:"target_type"`
	Semantics   string `json:"semantics"`
	Cardinality string `json:"cardinality"`
	Scenario    string `json:"scenario,omitempty"`
	Order       int    `json:"order,omitempty"`
	Capability  string `json:"capability,omitempty"`
	ModuleID    string `json:"module_id"`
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
	Workflow          *Workflow               `json:"workflow,omitempty"`
	Version           string                  `json:"version,omitempty"`
	DependsOn         map[string]any          `json:"depends_on,omitempty"`
	Entries           map[string]string       `json:"entries,omitempty"`
	Compatibility     map[string]any          `json:"compatibility,omitempty"`
	Extension         map[string]any          `json:"extension,omitempty"`
	Children          []string                `json:"children,omitempty"`
	ObjectTypes       []ObjectTypeRef         `json:"object_types,omitempty"`
	Relations         []RelationRef           `json:"relations,omitempty"`
	Functions         []FunctionRef           `json:"functions,omitempty"`
}

// FunctionRef is one independent function declared by a module manifest.
type FunctionRef struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Description   string          `json:"description,omitempty"`
	Handler       FunctionHandler `json:"handler"`
	Category      string          `json:"category"`
	CategoryTitle string          `json:"category_title"`
	CategoryOrder int             `json:"category_order"`
	SubjectTypes  []string        `json:"subject_types"`
	Audience      string          `json:"audience"`
	SideEffect    string          `json:"side_effect"`
	Mode          string          `json:"mode,omitempty"`
	Inputs        []FunctionField `json:"inputs,omitempty"`
	Outputs       []FunctionField `json:"outputs,omitempty"`
	ModuleID      string          `json:"module_id,omitempty"`
}

type FunctionHandler struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type FunctionField struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Description string   `json:"description,omitempty"`
	Enum        []string `json:"enum,omitempty"`
}

// moduleManifest is the V5 module.json contract. Only fields the loader
// needs are decoded here; the builder owns full schema validation.
type moduleManifest struct {
	SchemaVersion string            `json:"schema_version"`
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Version       string            `json:"version"`
	DisplayName   string            `json:"display_name"`
	Parent        *string           `json:"parent"`
	DependsOn     map[string]any    `json:"depends_on"`
	Provides      moduleProvides    `json:"provides"`
	Compatibility map[string]any    `json:"compatibility"`
	Entries       map[string]string `json:"entries"`
	Children      []string          `json:"children"`
	Extension     map[string]any    `json:"extension"`
	Relations     []moduleRelation  `json:"relations"`
}

type moduleProvides struct {
	Capabilities []string           `json:"capabilities"`
	ObjectTypes  []moduleObjectType `json:"object_types"`
	Functions    []FunctionRef      `json:"functions"`
}

type moduleObjectType struct {
	Name          string           `json:"name"`
	DisplayName   string           `json:"display_name"`
	Identity      string           `json:"identity"`
	Category      string           `json:"category"`
	CategoryTitle string           `json:"category_title"`
	CategoryOrder int              `json:"category_order"`
	Match         *ObjectTypeMatch `json:"match,omitempty"`
}

type moduleRelation struct {
	SourceType  string `json:"source_type"`
	TargetType  string `json:"target_type"`
	Semantics   string `json:"semantics"`
	Cardinality string `json:"cardinality"`
	Discovery   *struct {
		Scenario   string `json:"scenario"`
		Order      int    `json:"order"`
		Capability string `json:"capability"`
	} `json:"discovery"`
}

type Registry struct {
	Root         string
	Nodes        map[string]*Node
	Capabilities map[string]*Feature

	// Implementations lists every module path that declares a capability ID,
	// including adapters that implement a group contract.
	Implementations map[string][]string
	Functions       map[string]*FunctionRef

	// capabilityKinds records the declaring module type for each capability so a
	// group contract can replace an adapter implementation loaded earlier.
	capabilityKinds map[string]string
}

// Load scans the tree for module.json files and indexes nodes by path and
// capabilities by canonical ID. A legacy 00_manifest.json is an error.
func Load(root string) (*Registry, error) {
	registry := &Registry{
		Root:            root,
		Nodes:           make(map[string]*Node),
		Capabilities:    make(map[string]*Feature),
		Implementations: make(map[string][]string),
		Functions:       make(map[string]*FunctionRef),
		capabilityKinds: make(map[string]string),
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	type loadedNode struct {
		node     *Node
		isModule bool
	}
	loaded := make([]loadedNode, 0)
	idToPath := make(map[string]string)
	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != absRoot {
				switch entry.Name() {
				case "dist", "node_modules", "__pycache__", ".git", "bin":
					return fs.SkipDir
				}
			}
			// project/docs holds manuals and examples, never runtime modules.
			if path == filepath.Join(absRoot, "docs") {
				return fs.SkipDir
			}
			return nil
		}
		name := entry.Name()
		if name == "00_manifest.json" {
			return fmt.Errorf("%s: legacy 00_manifest.json is retired; use module.json", path)
		}
		if name != "module.json" {
			return nil
		}
		dir := filepath.Dir(path)
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var node Node
		isModule := true
		if isModule {
			var manifest moduleManifest
			if jsonErr := json.Unmarshal(raw, &manifest); jsonErr != nil {
				return fmt.Errorf("%s: %w", path, jsonErr)
			}
			node = Node{
				SchemaVersion: manifest.SchemaVersion,
				ID:            manifest.ID,
				Kind:          manifest.Type,
				Title:         manifest.DisplayName,
				Parent:        manifest.Parent,
				Version:       manifest.Version,
				DependsOn:     manifest.DependsOn,
				Entries:       manifest.Entries,
				Compatibility: manifest.Compatibility,
				Extension:     manifest.Extension,
				Children:      manifest.Children,
			}
			for _, capability := range manifest.Provides.Capabilities {
				node.Features = append(node.Features, Feature{
					ID:       capability,
					Title:    capability,
					Mode:     "async",
					Progress: "step",
				})
			}
			for _, objectType := range manifest.Provides.ObjectTypes {
				node.ObjectTypes = append(node.ObjectTypes, ObjectTypeRef{
					Name:          objectType.Name,
					DisplayName:   objectType.DisplayName,
					Identity:      objectType.Identity,
					Category:      objectType.Category,
					CategoryTitle: objectType.CategoryTitle,
					CategoryOrder: objectType.CategoryOrder,
					ModuleID:      manifest.ID,
					Match:         objectType.Match,
				})
			}
			for _, relation := range manifest.Relations {
				ref := RelationRef{
					SourceType:  relation.SourceType,
					TargetType:  relation.TargetType,
					Semantics:   relation.Semantics,
					Cardinality: relation.Cardinality,
					ModuleID:    manifest.ID,
				}
				if relation.Discovery != nil {
					ref.Scenario = relation.Discovery.Scenario
					ref.Order = relation.Discovery.Order
					ref.Capability = relation.Discovery.Capability
				}
				node.Relations = append(node.Relations, ref)
			}
			for index := range manifest.Provides.Functions {
				function := manifest.Provides.Functions[index]
				function.ModuleID = manifest.ID
				node.Functions = append(node.Functions, function)
				if _, exists := registry.Functions[function.ID]; !exists {
					copyFunction := function
					registry.Functions[function.ID] = &copyFunction
				}
			}
			if entry := strings.TrimSpace(manifest.Entries["workflow"]); entry != "" {
				workflow, workflowErr := loadWorkflow(dir, entry, manifest.ID)
				if workflowErr != nil {
					return fmt.Errorf("%s: %w", path, workflowErr)
				}
				node.Workflow = workflow
			}
			node.Path, err = modulePath(absRoot, dir)
			if err != nil {
				return err
			}
		} else {
			if jsonErr := json.Unmarshal(raw, &node); jsonErr != nil {
				return fmt.Errorf("%s: %w", path, jsonErr)
			}
		}
		if node.ID == "" {
			return fmt.Errorf("%s: manifest id is empty", path)
		}
		if _, exists := registry.Nodes[node.Path]; exists {
			return fmt.Errorf("%s: duplicate node path %q", path, node.Path)
		}
		if existingPath, exists := idToPath[node.ID]; exists && existingPath != node.Path {
			return fmt.Errorf("%s: duplicate module id %q (already %q)", path, node.ID, existingPath)
		}
		idToPath[node.ID] = node.Path
		copyNode := node
		registry.Nodes[node.Path] = &copyNode
		seen := make(map[string]struct{}, len(copyNode.Features))
		for i := range copyNode.Features {
			feature := &copyNode.Features[i]
			if feature.ID == "" {
				return fmt.Errorf("%s: feature id is empty", path)
			}
			if _, duplicate := seen[feature.ID]; duplicate {
				return fmt.Errorf("%s: duplicate feature id %q", path, feature.ID)
			}
			seen[feature.ID] = struct{}{}
			registry.Implementations[feature.ID] = append(
				registry.Implementations[feature.ID],
				copyNode.Path,
			)
			previousKind, exists := registry.capabilityKinds[feature.ID]
			if !exists {
				registry.Capabilities[feature.ID] = feature
				registry.capabilityKinds[feature.ID] = copyNode.Kind
				continue
			}
			currentRole := capabilityRole(copyNode.Kind)
			previousRole := capabilityRole(previousKind)
			if currentRole == "contract" {
				// Only one group/service may own a capability ID. An adapter or a
				// legacy declaration loaded earlier is an implementation and is
				// replaced by the contract declaration.
				if previousRole == "contract" {
					return fmt.Errorf("%s: duplicate capability owner %q", path, feature.ID)
				}
				registry.Capabilities[feature.ID] = feature
				registry.capabilityKinds[feature.ID] = copyNode.Kind
			}
		}
		loaded = append(loaded, loadedNode{node: &copyNode, isModule: isModule})
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, item := range loaded {
		if !item.isModule || item.node.Parent == nil {
			continue
		}
		if parentPath, ok := idToPath[*item.node.Parent]; ok {
			parent := parentPath
			item.node.Parent = &parent
		}
	}
	for _, node := range registry.Nodes {
		if node.Workflow == nil {
			continue
		}
		for _, step := range node.Workflow.Steps {
			if step.Function != "" {
				if _, ok := registry.Functions[step.Function]; ok {
					continue
				}
				return nil, fmt.Errorf("%s: workflow step %q function %q is not registered", node.Path, step.ID, step.Function)
			}
			if _, ok := registry.Capabilities[step.Capability]; ok {
				continue
			}
			if len(registry.Implementations[step.Capability]) > 0 {
				continue
			}
			return nil, fmt.Errorf("%s: workflow step %q capability %q is not registered", node.Path, step.ID, step.Capability)
		}
	}
	if err := validateCredentialTypes(registry.Nodes); err != nil {
		return nil, err
	}
	return registry, nil
}

type accessCredentialTypeDecl struct {
	CredentialTypes []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"credential_types"`
}

// validateCredentialTypes enforces backend-owned, globally unique credential type id and title.
func validateCredentialTypes(nodes map[string]*Node) error {
	paths := make([]string, 0, len(nodes))
	for path := range nodes {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	ids := map[string]string{}
	titles := map[string]string{}
	for _, path := range paths {
		node := nodes[path]
		if node == nil || node.Extension == nil {
			continue
		}
		raw, ok := node.Extension["access"]
		if !ok {
			continue
		}
		encoded, err := json.Marshal(raw)
		if err != nil {
			return fmt.Errorf("%s: encode access declaration: %w", path, err)
		}
		var decl accessCredentialTypeDecl
		if err := json.Unmarshal(encoded, &decl); err != nil {
			return fmt.Errorf("%s: decode access credential_types: %w", path, err)
		}
		for _, item := range decl.CredentialTypes {
			id := strings.TrimSpace(item.ID)
			title := strings.TrimSpace(item.Title)
			if id == "" {
				return fmt.Errorf("%s: credential type id is empty", path)
			}
			if title == "" {
				return fmt.Errorf("%s: credential type %q title is empty", path, id)
			}
			if previous, exists := ids[id]; exists {
				return fmt.Errorf("%s: duplicate credential type id %q (already declared in %s)", path, id, previous)
			}
			if previous, exists := titles[title]; exists {
				return fmt.Errorf("%s: duplicate credential type title %q (already declared in %s)", path, title, previous)
			}
			ids[id] = path
			titles[title] = path
		}
	}
	return nil
}

// capabilityRole classifies a module type for capability ownership: group and
// service own contracts, adapter only implements them, everything else is a
// legacy declaration treated like an implementation.
func capabilityRole(kind string) string {
	switch kind {
	case "group", "service":
		return "contract"
	case "adapter":
		return "adapter"
	default:
		return "other"
	}
}

func modulePath(root, dir string) (string, error) {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return "", err
	}
	if rel == "." {
		return "", nil
	}
	return filepath.ToSlash(rel), nil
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

// CapabilityOwner returns the module ID declaring a capability, or "" when unknown.
func (r *Registry) CapabilityOwner(id string) string {
	for _, node := range r.Nodes {
		for _, feature := range node.Features {
			if feature.ID == id {
				return node.ID
			}
		}
	}
	return ""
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
