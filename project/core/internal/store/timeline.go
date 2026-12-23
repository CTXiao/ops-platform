package store

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/logging"
)

// TimelineStore records object and relation lifecycle events into the unified
// log envelope. It never adds a second history table.
type TimelineStore struct {
	storage.Store
	sink logging.Sink
}

// NewTimeline wraps a store so writes also produce queryable timeline events.
func NewTimeline(inner storage.Store, sink logging.Sink) *TimelineStore {
	return &TimelineStore{Store: inner, sink: sink}
}

var timelineSeq atomic.Uint64

func (s *TimelineStore) record(ctx context.Context, entry logging.Envelope) {
	if s.sink == nil {
		return
	}
	entry.Time = time.Now().UTC()
	if entry.TraceID == "" {
		entry.TraceID = "timeline"
	}
	entry.ID = fmt.Sprintf("timeline-%d-%d", entry.Time.UnixNano(), timelineSeq.Add(1))
	entry.SpanID = entry.ID
	_ = s.sink.SaveLog(ctx, entry)
}

func (s *TimelineStore) lookupAsset(ctx context.Context, value storage.Asset) *storage.Asset {
	if value.ID != "" {
		if found, err := s.GetAsset(ctx, value.ID); err == nil {
			return found
		}
	}
	if value.IdentityKey != "" {
		assets, err := s.ListAssets(ctx, value.ObjectType)
		if err != nil {
			return nil
		}
		for index := range assets {
			if strings.EqualFold(strings.TrimSpace(assets[index].IdentityKey), strings.TrimSpace(value.IdentityKey)) {
				return &assets[index]
			}
		}
	}
	return nil
}

// UpsertAsset records created/updated with before and after snapshots.
func (s *TimelineStore) UpsertAsset(ctx context.Context, value storage.Asset) error {
	before := s.lookupAsset(ctx, value)
	if err := s.Store.UpsertAsset(ctx, value); err != nil {
		return err
	}
	after := s.lookupAsset(ctx, value)
	change := "created"
	attrs := map[string]any{"change": change}
	if before != nil {
		change = "updated"
		attrs["change"] = change
		attrs["before"] = assetSnapshot(before)
	}
	if after != nil {
		attrs["identity_key"] = after.IdentityKey
		attrs["after"] = assetSnapshot(after)
	}
	objectID := value.ID
	objectType := value.ObjectType
	if after != nil {
		objectID = after.ID
		objectType = after.ObjectType
	}
	s.record(ctx, logging.Envelope{
		Kind:        logging.KindAudit,
		Level:       logging.LevelInfo,
		ObjectType:  objectType,
		ObjectID:    objectID,
		ExecutionID: value.LastExecutionID,
		Message:     "asset " + change,
		Attrs:       attrs,
	})
	return nil
}

// UpsertAssociation records the edge on both endpoints so either object's
// timeline shows it.
func (s *TimelineStore) UpsertAssociation(ctx context.Context, value storage.Association) error {
	before, _ := s.GetAssociation(ctx, value.ID)
	if err := s.Store.UpsertAssociation(ctx, value); err != nil {
		return err
	}
	change := "added"
	if before != nil {
		change = "updated"
	}
	for _, endpoint := range []struct {
		id   string
		role string
	}{{value.SourceID, "source"}, {value.TargetID, "target"}} {
		objectType := "association"
		if asset, err := s.GetAsset(ctx, endpoint.id); err == nil {
			objectType = asset.ObjectType
		}
		attrs := map[string]any{
			"change":       change,
			"role":         endpoint.role,
			"source_id":    value.SourceID,
			"target_id":    value.TargetID,
			"semantics":    value.Kind,
			"execution_id": value.ExecutionID,
		}
		if value.Evidence != nil {
			attrs["evidence"] = value.Evidence
		}
		s.record(ctx, logging.Envelope{
			Kind:        logging.KindAudit,
			Level:       logging.LevelInfo,
			ObjectType:  objectType,
			ObjectID:    endpoint.id,
			ExecutionID: value.ExecutionID,
			Message:     "association " + change,
			Attrs:       attrs,
		})
	}
	return nil
}

func assetSnapshot(value *storage.Asset) map[string]any {
	if value == nil {
		return nil
	}
	return map[string]any{
		"id":           value.ID,
		"object_type":  value.ObjectType,
		"name":         value.Name,
		"identity_key": value.IdentityKey,
		"ip":           value.IP,
		"vendor":       value.Vendor,
		"os":           value.OS,
		"version":      value.Version,
		"labels":       value.Labels,
	}
}
