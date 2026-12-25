package api

import (
	"encoding/json"
	"sort"
	"strings"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/internal/registry"
)

type moduleAccessDecl struct {
	CredentialTypes []accessapi.CredentialType `json:"credential_types"`
	Collectors      []struct {
		ID              string   `json:"id"`
		Title           string   `json:"title"`
		Function        string   `json:"function"`
		RangeTypes      []string `json:"range_types"`
		CredentialTypes []string `json:"credential_types"`
		Automatic       bool     `json:"automatic"`
		Exclusive       bool     `json:"exclusive,omitempty"`
		Confirm         bool     `json:"confirm,omitempty"`
	} `json:"collectors"`
}

func nodeByIDIn(nodes map[string]*registry.Node, id string) *registry.Node {
	if node, ok := nodes[id]; ok && node.ID == id {
		return node
	}
	for _, node := range nodes {
		if node.ID == id {
			return node
		}
	}
	return nil
}

func modulePathOf(nodes map[string]*registry.Node, id string) []string {
	path := make([]string, 0)
	seen := map[string]bool{}
	current := nodeByIDIn(nodes, id)
	for current != nil && !seen[current.ID] {
		seen[current.ID] = true
		path = append([]string{current.ID}, path...)
		if current.Parent == nil {
			break
		}
		current = nodes[*current.Parent]
	}
	return path
}

func (s *Server) sourceForModule(moduleID, capabilityID, functionID string) accessapi.SourceRef {
	node := nodeByIDIn(s.Registry.Nodes, moduleID)
	title := moduleID
	version := ""
	if node != nil {
		title = node.Title
		version = node.Version
	}
	sourceID := moduleID
	if capabilityID != "" {
		sourceID += ":" + capabilityID
	} else if functionID != "" {
		sourceID += ":" + functionID
	}
	return accessapi.SourceRef{ID: sourceID, Title: title, ModuleID: moduleID, ModulePath: modulePathOf(s.Registry.Nodes, moduleID), CapabilityID: capabilityID, FunctionID: functionID, Version: version}
}

func (s *Server) configSource() accessapi.SourceRef {
	if nodeByIDIn(s.Registry.Nodes, "system") != nil {
		ref := s.sourceForModule("system", "system.access.config", "")
		ref.Title = "项目接入配置"
		return ref
	}
	return accessapi.SourceRef{ID: "system.access.config", Title: "项目接入配置", ModuleID: "system", ModulePath: []string{"system"}}
}

func decodeModuleAccess(node *registry.Node) moduleAccessDecl {
	var decl moduleAccessDecl
	if node == nil || node.Extension == nil {
		return decl
	}
	raw, ok := node.Extension["access"]
	if !ok {
		return decl
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return decl
	}
	_ = json.Unmarshal(encoded, &decl)
	return decl
}

func (s *Server) credentialTypes() []accessapi.CredentialType {
	out := make([]accessapi.CredentialType, 0)
	for _, node := range s.enabledNodes() {
		decl := decodeModuleAccess(node)
		for _, item := range decl.CredentialTypes {
			if strings.TrimSpace(item.ID) == "" {
				continue
			}
			item.ModuleID = node.ID
			item.ModulePath = modulePathOf(s.Registry.Nodes, node.ID)
			item.Version = node.Version
			if strings.TrimSpace(item.Title) == "" {
				item.Title = item.ID
			}
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Server) accessCatalog() accessapi.Catalog {
	types := s.credentialTypes()
	sources := make([]accessapi.SourceRef, 0)
	collectors := make([]accessapi.CollectorDecl, 0)
	for _, node := range s.enabledNodes() {
		sources = append(sources, accessapi.SourceRef{ID: node.ID, Title: node.Title, ModuleID: node.ID, ModulePath: modulePathOf(s.Registry.Nodes, node.ID), Version: node.Version})
		decl := decodeModuleAccess(node)
		for _, item := range decl.Collectors {
			collectors = append(collectors, accessapi.CollectorDecl{
				ID: item.ID, Title: item.Title, FunctionID: item.Function, RangeTypes: item.RangeTypes, CredentialTypes: item.CredentialTypes, Automatic: item.Automatic, Exclusive: item.Exclusive, Confirm: item.Confirm,
				Source: s.sourceForModule(node.ID, "", item.Function),
			})
		}
	}
	return accessapi.Catalog{RangeTypes: accessapi.RangeTypes(), CredentialTypes: types, Sources: sources, Collectors: collectors}
}
