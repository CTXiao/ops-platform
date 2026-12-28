// Package errors defines stable API error codes. Codes never carry variable text.
package errors

import (
	"net/http"
)

// Code is a stable, namespaced API error code.
type Code string

const (
	InvalidBody          Code = "api.invalid_body"
	Unauthenticated      Code = "auth.unauthenticated"
	Forbidden            Code = "auth.forbidden"
	CapabilityDisabled   Code = "capability.not_enabled"
	CapabilityUnknown    Code = "capability.unknown"
	ExecutionNotFound    Code = "execution.not_found"
	ProjectNotFound        Code = "project.not_found"
	ProjectScopeRequired   Code = "project.scope_required"
	ProjectConflict        Code = "project.conflict"
	ProjectTransferInvalid Code = "project.transfer_invalid"
	CandidateNotFound    Code = "candidate.not_found"
	CandidateInvalid     Code = "candidate.invalid"
	ActionNotApplicable  Code = "action.not_applicable"
	FunctionNotFound     Code = "function.not_found"
	ObjectNotFound       Code = "object.not_found"
	ObjectTypeUnknown    Code = "object.type_unknown"
	ArtifactNotFound     Code = "artifact.not_found"
	AssociationInvalid   Code = "association.invalid"
	DiscoveryUnknown     Code = "discovery.unknown_scenario"
	DiscoveryInvalid     Code = "discovery.invalid"
	TraceNotFound        Code = "trace.not_found"
	TraceDisabled        Code = "trace.disabled"
	AccessNotFound       Code = "access.not_found"
	StreamUnsupported    Code = "api.stream_unsupported"
	Internal             Code = "api.internal"
)

var status = map[Code]int{
	InvalidBody:          http.StatusBadRequest,
	Unauthenticated:      http.StatusUnauthorized,
	Forbidden:            http.StatusForbidden,
	CapabilityDisabled:   http.StatusBadRequest,
	CapabilityUnknown:    http.StatusBadRequest,
	ExecutionNotFound:    http.StatusNotFound,
	ProjectNotFound:        http.StatusNotFound,
	ProjectScopeRequired:   http.StatusBadRequest,
	ProjectConflict:        http.StatusConflict,
	ProjectTransferInvalid: http.StatusUnprocessableEntity,
	CandidateNotFound:    http.StatusNotFound,
	CandidateInvalid:     http.StatusBadRequest,
	ActionNotApplicable:  http.StatusBadRequest,
	FunctionNotFound:     http.StatusNotFound,
	ObjectNotFound:       http.StatusNotFound,
	ObjectTypeUnknown:    http.StatusBadRequest,
	ArtifactNotFound:     http.StatusNotFound,
	AssociationInvalid:   http.StatusBadRequest,
	DiscoveryUnknown:     http.StatusBadRequest,
	DiscoveryInvalid:     http.StatusBadRequest,
	TraceNotFound:        http.StatusNotFound,
	TraceDisabled:        http.StatusNotFound,
	AccessNotFound:       http.StatusNotFound,
	StreamUnsupported:    http.StatusInternalServerError,
	Internal:             http.StatusInternalServerError,
}

// Status returns the HTTP status bound to a code.
func Status(code Code) int {
	if value, ok := status[code]; ok {
		return value
	}
	return http.StatusInternalServerError
}

// Response is the only API error body shape.
type Response struct {
	Error string `json:"error"`
	Code  Code   `json:"code"`
}
