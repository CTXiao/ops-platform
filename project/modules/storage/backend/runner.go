package backend

import (
	"context"
	"errors"
)

// ErrReadOnlyViolation is returned when a query or observation is not in the
// fixed read-only whitelist. It fails closed without executing anything.
var ErrReadOnlyViolation = errors.New("storage: read-only query whitelist violation")

// Fixed read-only query IDs. No write, heal, start/stop, rebalance, or
// configuration operation is representable by this whitelist.
const (
	QueryGlusterPeerList   = "gluster.peer.list"
	QueryGlusterVolumeList = "gluster.volume.list"
	QueryCTDBStatus        = "ctdb.status"
	QueryCTDBNodestatus    = "ctdb.nodestatus"
	QueryGaneshaExportList = "ganesha.export.list"
	QuerySambaShareList    = "samba.share.list"
)

// QuerySpec describes one whitelisted read-only query.
type QuerySpec struct {
	ID        string
	Component string
}

// readOnlyQuerySpecs is the single read-only whitelist for the storage
// inventory. Snapshot observations are validated against it and live runner
// dispatch only iterates it.
var readOnlyQuerySpecs = []QuerySpec{
	{ID: QueryGlusterPeerList, Component: "gluster"},
	{ID: QueryGlusterVolumeList, Component: "gluster"},
	{ID: QueryCTDBStatus, Component: "ctdb"},
	{ID: QueryCTDBNodestatus, Component: "ctdb"},
	{ID: QueryGaneshaExportList, Component: "ganesha"},
	{ID: QuerySambaShareList, Component: "samba"},
}

// ReadOnlyQueries returns a copy of the fixed read-only query IDs.
func ReadOnlyQueries() []string {
	out := make([]string, 0, len(readOnlyQuerySpecs))
	for _, spec := range readOnlyQuerySpecs {
		out = append(out, spec.ID)
	}
	return out
}

// IsReadOnlyQuery reports whether the query ID is in the fixed read-only
// whitelist.
func IsReadOnlyQuery(query string) bool {
	for _, spec := range readOnlyQuerySpecs {
		if spec.ID == query {
			return true
		}
	}
	return false
}

func queryComponent(query string) string {
	for _, spec := range readOnlyQuerySpecs {
		if spec.ID == query {
			return spec.Component
		}
	}
	return "unknown"
}

// Runner executes one whitelisted read-only query and returns a controlled
// observation. Implementations must never perform writes or return artifacts
// containing raw answers to the caller as output; the handler keeps Payload in
// memory only and never serializes it into the inventory.
type Runner interface {
	Run(ctx context.Context, query string) (Observation, error)
}

// UnsupportedRunner is the explicit default when no live read-only adapter has
// been sampled or verified for a component. It never executes commands and
// never fabricates objects; every whitelisted query degrades to unsupported.
type UnsupportedRunner struct {
	Reason string
}

// Run returns an explicit unsupported observation for whitelisted queries and
// ErrReadOnlyViolation for anything outside the whitelist.
func (r UnsupportedRunner) Run(_ context.Context, query string) (Observation, error) {
	if !IsReadOnlyQuery(query) {
		return Observation{}, ErrReadOnlyViolation
	}
	reason := canonicalReason(r.Reason)
	if reason == "" || reason == "unknown" {
		reason = "not_supported"
	}
	return Observation{Query: query, Status: StatusUnsupported, Reason: reason}, nil
}
