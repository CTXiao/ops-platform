package api

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/internal/registry"
)

const (
	registryListDefaultLimit = 100
	registryListMaxLimit     = 500
)

// modules lists the enabled module tree. It intentionally omits command
// templates and credentials; only identity, structure, and entries are public.
func (s *Server) modules(w http.ResponseWriter, r *http.Request) {
	nodes := s.enabledNodes()
	items := make([]map[string]any, 0, len(nodes))
	for _, node := range nodes {
		parent := ""
		if node.Parent != nil {
			if parentNode, ok := s.Registry.Nodes[*node.Parent]; ok {
				parent = parentNode.ID
			}
		}
		children := make([]string, 0, len(node.Children))
		for _, child := range node.Children {
			if s.moduleAvailable(child) {
				children = append(children, child)
			}
		}
		items = append(items, map[string]any{
			"id":       node.ID,
			"type":     node.Kind,
			"title":    node.Title,
			"parent":   parent,
			"children": children,
			"entries":  node.Entries,
		})
	}
	page, next := paginateRegistryItems(w, r, items)
	if page == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": page, "next_cursor": next})
}

// workflows lists enabled orchestration packages and their parsed steps.
func (s *Server) workflows(w http.ResponseWriter, r *http.Request) {
	nodes := s.enabledNodes()
	items := make([]map[string]any, 0)
	for _, node := range nodes {
		if node.Workflow == nil {
			continue
		}
		items = append(items, map[string]any{
			"id":           node.Workflow.ID,
			"title":        node.Workflow.Title,
			"module":       node.ID,
			"inputs":       node.Workflow.Inputs,
			"steps":        node.Workflow.Steps,
			"action_scope": node.Workflow.ActionScope,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i]["id"].(string) < items[j]["id"].(string)
	})
	page, next := paginateRegistryItems(w, r, items)
	if page == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": page, "next_cursor": next})
}

func (s *Server) enabledNodes() []*registry.Node {
	nodes := make([]*registry.Node, 0, len(s.Registry.Nodes))
	for _, node := range s.Registry.Nodes {
		if s.moduleAvailable(node.ID) {
			nodes = append(nodes, node)
		}
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	return nodes
}

// moduleAvailable also requires every ancestor to be enabled, matching the
// launcher's parent-enablement rule.
func (s *Server) moduleAvailable(id string) bool {
	node := s.nodeByID(id)
	if node == nil || !s.moduleEnabled(id) {
		return false
	}
	for node.Parent != nil && *node.Parent != "" {
		parent, ok := s.Registry.Nodes[*node.Parent]
		if !ok || !s.moduleEnabled(parent.ID) {
			return false
		}
		node = parent
	}
	return true
}

func (s *Server) nodeByID(id string) *registry.Node {
	for _, node := range s.Registry.Nodes {
		if node.ID == id {
			return node
		}
	}
	return nil
}

func paginateRegistryItems(w http.ResponseWriter, r *http.Request, items []map[string]any) ([]map[string]any, string) {
	limit := registryListDefaultLimit
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			writeError(w, apierrors.InvalidBody, "limit must be a positive integer")
			return nil, ""
		}
		if parsed > registryListMaxLimit {
			parsed = registryListMaxLimit
		}
		limit = parsed
	}
	start := 0
	if cursor := strings.TrimSpace(r.URL.Query().Get("cursor")); cursor != "" {
		for start < len(items) && itemID(items[start]) <= cursor {
			start++
		}
	}
	if start > len(items) {
		start = len(items)
	}
	end := start + limit
	if end > len(items) {
		end = len(items)
	}
	next := ""
	if end < len(items) {
		next = itemID(items[end-1])
	}
	return items[start:end], next
}

func itemID(item map[string]any) string {
	id, _ := item["id"].(string)
	return id
}
