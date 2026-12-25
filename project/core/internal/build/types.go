// Package build scans module.json files and produces the registration plan
// consumed by the platform launcher. It validates the V5 module contract;
// it does not write files, run modules, or expose a main function.
package build

import (
	"encoding/json"
	"regexp"
)

// Module types accepted by the V5 contract.
const (
	TypeGroup         = "group"
	TypeAdapter       = "adapter"
	TypeService       = "service"
	TypeOrchestration = "orchestration"
)

var (
	moduleRoots  = map[string]bool{"modules": true, "orchestrations": true, "packages": true}
	moduleTypes  = map[string]bool{TypeGroup: true, TypeAdapter: true, TypeService: true, TypeOrchestration: true}
	entryKeys    = map[string]bool{"backend": true, "frontend": true, "api": true, "db": true, "docs": true, "workflow": true, "commands": true}
	capabilityRE = regexp.MustCompile(`^[a-z][a-z0-9]*([.][a-z][a-z0-9]*)*[.][a-z][a-z0-9_]*$`)
	contractRE   = regexp.MustCompile(`^[a-z][a-z0-9]*([.][a-z][a-z0-9]*)*@[0-9]+[.]x$`)
	segmentRE    = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	semverRE     = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$`)
	requiredKeys = []string{"schema_version", "id", "type", "version", "display_name", "parent", "depends_on", "provides", "compatibility", "entries", "children"}
	skipDirs     = map[string]bool{".git": true, "node_modules": true, "dist": true, "docs": true, "bin": true, "data": true, "conf": true}
)

// DependsOn declares module, contract, and platform dependencies.
type DependsOn struct {
	Modules   []string `json:"modules"`
	Contracts []string `json:"contracts"`
	Platform  string   `json:"platform"`
}

// Provides lists capability IDs. A group declares contracts; an adapter
// lists the implementations it supplies.
type Provides struct {
	Capabilities []string         `json:"capabilities"`
	ObjectTypes  []ObjectTypeDecl `json:"object_types,omitempty"`
	Functions    []FunctionDecl   `json:"functions,omitempty"`
}

// FunctionHandler maps a function to its execution implementation.
type FunctionHandler struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// FunctionField is one named function input or output.
type FunctionField struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Description string   `json:"description,omitempty"`
	Enum        []string `json:"enum,omitempty"`
}

// FunctionDecl is one independent, callable function declared by a module.
type FunctionDecl struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Description   string          `json:"description,omitempty"`
	Handler       FunctionHandler `json:"handler"`
	Category      string          `json:"category"`
	CategoryTitle string          `json:"category_title"`
	CategoryOrder int             `json:"category_order"`
	SubjectTypes  *[]string       `json:"subject_types"`
	Audience      string          `json:"audience"`
	SideEffect    string          `json:"side_effect"`
	Mode          string          `json:"mode,omitempty"`
	Inputs        []FunctionField `json:"inputs,omitempty"`
	Outputs       []FunctionField `json:"outputs,omitempty"`
}

// ObjectTypeMatch declares evidence signals that match an object type.
type ObjectTypeMatch struct {
	Signals []string `json:"signals"`
}

// ObjectTypeDecl is one managed object kind declared by a module.
type ObjectTypeDecl struct {
	Name          string           `json:"name"`
	DisplayName   string           `json:"display_name"`
	Identity      string           `json:"identity"`
	Category      string           `json:"category"`
	CategoryTitle string           `json:"category_title"`
	CategoryOrder int              `json:"category_order"`
	Match         *ObjectTypeMatch `json:"match,omitempty"`
}

// RelationDecl is one declared edge between two object types.
type RelationDecl struct {
	SourceType  string         `json:"source_type"`
	TargetType  string         `json:"target_type"`
	Semantics   string         `json:"semantics"`
	Cardinality string         `json:"cardinality"`
	Discovery   *DiscoveryDecl `json:"discovery,omitempty"`
}

// DiscoveryDecl places one declared edge in a scenario order.
type DiscoveryDecl struct {
	Scenario   string `json:"scenario"`
	Order      int    `json:"order"`
	Capability string `json:"capability"`
}

// Compatibility narrows where a module may be used.
type Compatibility struct {
	ObjectTypes []string `json:"object_types"`
	Vendors     []string `json:"vendors"`
	Models      []string `json:"models"`
	OSVersions  []string `json:"os_versions"`
}

// Module is one decoded and validated module.json.
type Module struct {
	SchemaVersion string            `json:"schema_version"`
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Version       string            `json:"version"`
	DisplayName   string            `json:"display_name"`
	Parent        *string           `json:"parent"`
	DependsOn     DependsOn         `json:"depends_on"`
	Provides      Provides          `json:"provides"`
	Compatibility Compatibility     `json:"compatibility"`
	Entries       map[string]string `json:"entries"`
	Relations     []RelationDecl    `json:"relations,omitempty"`
	// Packaged marks a single-directory product: backend/api source is compiled
	// into the binary, so only runtime assets must exist on disk.
	Packaged  bool                       `json:"packaged,omitempty"`
	Children  []string                   `json:"children"`
	Extension map[string]json.RawMessage `json:"extension,omitempty"`
	Path      string                     `json:"path"`

	dir      string
	rootName string
	segments []string
}

// Plan is the deterministic registration plan returned by Scan.
type Plan struct {
	Root         string                 `json:"root"`
	Modules      map[string]*Module     `json:"modules"`
	Capabilities map[string][]string    `json:"capabilities"`
	Order        []string               `json:"order"`
	UIFragments  map[string]*UIFragment `json:"ui_fragments,omitempty"`
	Functions    map[string]string      `json:"functions,omitempty"`
}

// UIFragment is the resolved frontend declaration for one module. Parent
// slots and components are already merged into the child at build time.
type UIFragment struct {
	Module     string         `json:"module"`
	Extends    string         `json:"extends,omitempty"`
	ObjectType string         `json:"object_type,omitempty"`
	Slots      map[string]any `json:"slots"`
	Components []UIComponent  `json:"components,omitempty"`
}

// UIComponent is one controlled Vue fragment declared by a module.
type UIComponent struct {
	Module string `json:"module"`
	ID     string `json:"id"`
	File   string `json:"file"`
	Slot   string `json:"slot"`
}
