package store

import (
	"context"
	"fmt"
	"strings"

	"ops-platform/platform/core/api/storage"
)

// Edge is one declared relation used to validate association writes.
type Edge struct {
	SourceType string
	TargetType string
	Semantics  string
	Scenario   string
	Order      int
}

// ValidatedStore rejects associations that the manifest did not declare and
// stamps the discovery placement into the evidence.
type ValidatedStore struct {
	storage.Store
	edges map[string]Edge
}

// NewValidated wraps a store with the declared edge registry.
func NewValidated(inner storage.Store, edges []Edge) *ValidatedStore {
	index := make(map[string]Edge, len(edges))
	for _, edge := range edges {
		index[edgeKey(edge.SourceType, edge.TargetType, edge.Semantics)] = edge
	}
	return &ValidatedStore{Store: inner, edges: index}
}

func edgeKey(source, target, semantics string) string {
	return strings.ToLower(strings.TrimSpace(source)) + "|" +
		strings.ToLower(strings.TrimSpace(target)) + "|" +
		strings.ToLower(strings.TrimSpace(semantics))
}

func (s *ValidatedStore) UpsertAssociation(ctx context.Context, value storage.Association) error {
	source, err := s.GetAsset(ctx, value.SourceID)
	if err != nil {
		return fmt.Errorf("association source %q: %w", value.SourceID, err)
	}
	target, err := s.GetAsset(ctx, value.TargetID)
	if err != nil {
		return fmt.Errorf("association target %q: %w", value.TargetID, err)
	}
	edge, ok := s.edges[edgeKey(source.ObjectType, target.ObjectType, value.Kind)]
	if !ok {
		return fmt.Errorf("association %s -> %s (%s) is not declared", source.ObjectType, target.ObjectType, value.Kind)
	}
	if edge.Scenario != "" {
		if value.Evidence == nil {
			value.Evidence = map[string]any{}
		}
		if _, exists := value.Evidence["scenario"]; !exists {
			value.Evidence["scenario"] = edge.Scenario
		}
		if _, exists := value.Evidence["order"]; !exists {
			value.Evidence["order"] = edge.Order
		}
	}
	return s.Store.UpsertAssociation(ctx, value)
}
