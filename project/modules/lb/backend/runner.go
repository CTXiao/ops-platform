package backend

import (
	"context"
	"errors"
)

// ErrReadOnlyViolation is returned when a query or observation is not in the
// fixed read-only whitelist. It fails closed without executing anything.
var ErrReadOnlyViolation = errors.New("lb: read-only query whitelist violation")

// Fixed read-only query IDs. No configuration, add/remove/update, reload,
// restart, session, connection-table, capture, or private-key query exists.
const (
	QueryDPVSInstanceStatus = "dpvs.instance.status"
	QueryDPVSVSList         = "dpvs.vs.list"
	QueryDPVSRSList         = "dpvs.rs.list"
	QueryDPVSHealthSummary  = "dpvs.health.summary"
	QueryESLBInstanceStatus = "eslb.instance.status"
	QueryESLBVSList         = "eslb.vs.list"
	QueryESLBRSList         = "eslb.rs.list"
	QueryESLBHealthSummary  = "eslb.health.summary"
)

// QuerySpec describes one whitelisted read-only query.
type QuerySpec struct {
	ID        string
	Component string
	Product   string
}

// readOnlyQuerySpecs is the single read-only whitelist for the LB inventory.
// Snapshot observations are validated against it and live runner dispatch only
// iterates it.
var readOnlyQuerySpecs = []QuerySpec{
	{ID: QueryDPVSInstanceStatus, Component: "dpvs", Product: ProductDPVS},
	{ID: QueryDPVSVSList, Component: "dpvs", Product: ProductDPVS},
	{ID: QueryDPVSRSList, Component: "dpvs", Product: ProductDPVS},
	{ID: QueryDPVSHealthSummary, Component: "dpvs", Product: ProductDPVS},
	{ID: QueryESLBInstanceStatus, Component: "eslb", Product: ProductESLB},
	{ID: QueryESLBVSList, Component: "eslb", Product: ProductESLB},
	{ID: QueryESLBRSList, Component: "eslb", Product: ProductESLB},
	{ID: QueryESLBHealthSummary, Component: "eslb", Product: ProductESLB},
}

// ReadOnlyQueries returns a copy of the fixed read-only query IDs.
func ReadOnlyQueries() []string {
	out := make([]string, 0, len(readOnlyQuerySpecs))
	for _, spec := range readOnlyQuerySpecs {
		out = append(out, spec.ID)
	}
	return out
}

// IsReadOnlyQuery reports whether the query ID is in the fixed read-only whitelist.
func IsReadOnlyQuery(query string) bool {
	for _, spec := range readOnlyQuerySpecs {
		if spec.ID == query {
			return true
		}
	}
	return false
}

func queryProduct(query string) string {
	for _, spec := range readOnlyQuerySpecs {
		if spec.ID == query {
			return spec.Product
		}
	}
	return ""
}

// Runner executes one whitelisted read-only query and returns a controlled
// observation. Implementations must never perform writes or hand raw answers
// to artifacts; the handler keeps Payload in memory only.
type Runner interface {
	Run(ctx context.Context, query string) (Observation, error)
}

// UnsupportedRunner is the explicit default when no DPVS/ESLB live read-only
// adapter has been sampled or verified. It never executes commands, never
// guesses product/VS/RS health, and degrades every whitelisted query to unsupported.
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
