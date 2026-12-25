package api

import (
	"net/http"
	"sort"
)

// functions lists declared functions for enabled modules. Inputs/outputs are
// part of the public descriptor so the shell can render schema-driven panels.
func (s *Server) functions(w http.ResponseWriter, r *http.Request) {
	nodes := s.enabledNodes()
	items := make([]map[string]any, 0)
	for _, node := range nodes {
		for _, function := range node.Functions {
			items = append(items, map[string]any{
				"id":             function.ID,
				"title":          function.Title,
				"description":    function.Description,
				"handler":        function.Handler,
				"category":       function.Category,
				"category_title": function.CategoryTitle,
				"category_order": function.CategoryOrder,
				"subject_types":  function.SubjectTypes,
				"audience":       function.Audience,
				"side_effect":    function.SideEffect,
				"mode":           function.Mode,
				"inputs":         function.Inputs,
				"outputs":        function.Outputs,
				"module_id":      function.ModuleID,
			})
		}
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

// orchestrations lists enabled workflow definitions. Steps may reference a
// function or a legacy capability; inputs carry explicit output references.
func (s *Server) orchestrations(w http.ResponseWriter, r *http.Request) {
	nodes := s.enabledNodes()
	items := make([]map[string]any, 0)
	for _, node := range nodes {
		if node.Workflow == nil {
			continue
		}
		items = append(items, map[string]any{
			"id":             node.Workflow.ID,
			"title":          node.Workflow.Title,
			"description":    node.Workflow.Description,
			"category":       node.Workflow.Category,
			"category_title": node.Workflow.CategoryTitle,
			"category_order": node.Workflow.CategoryOrder,
			"subject_types":  node.Workflow.SubjectTypes,
			"action_scope":   node.Workflow.ActionScope,
			"module":         node.ID,
			"inputs":         node.Workflow.Inputs,
			"steps":          node.Workflow.Steps,
			"outputs":        node.Workflow.Outputs,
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
