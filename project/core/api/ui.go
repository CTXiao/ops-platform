package api

import (
	"net/http"
	"sort"
)

// UIFragment is the public, resolved frontend declaration for one module.
// It is produced by the builder and exposed read-only to the shell.
type UIFragment struct {
	Module     string         `json:"module"`
	Extends    string         `json:"extends,omitempty"`
	ObjectType string         `json:"object_type,omitempty"`
	Slots      map[string]any `json:"slots"`
	Components []UIComponent  `json:"components,omitempty"`
}

type UIComponent struct {
	Module string `json:"module"`
	ID     string `json:"id"`
	File   string `json:"file"`
	Slot   string `json:"slot"`
}

// WithUIFragments exposes resolved module fragments to the shell.
func WithUIFragments(fragments []UIFragment) Option {
	return func(s *Server) { s.UIFragments = fragments }
}

func (s *Server) uiFragments(w http.ResponseWriter, r *http.Request) {
	items := make([]map[string]any, 0, len(s.UIFragments))
	for _, fragment := range s.UIFragments {
		if !s.moduleAvailable(fragment.Module) {
			continue
		}
		items = append(items, map[string]any{
			"module":      fragment.Module,
			"extends":     fragment.Extends,
			"object_type": fragment.ObjectType,
			"slots":       fragment.Slots,
			"components":  fragment.Components,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i]["module"].(string) < items[j]["module"].(string)
	})
	page, next := paginateRegistryItems(w, r, items)
	if page == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": page, "next_cursor": next})
}
