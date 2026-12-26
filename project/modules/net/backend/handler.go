package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

// Handler parses a read-only observation snapshot into normalized objects,
// relations, evidence digests and per-capability states.
type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

var inlineCredentialKeys = map[string]bool{
	"password": true, "passwd": true, "pwd": true, "passphrase": true,
	"secret": true, "token": true, "api_key": true, "apikey": true,
	"private_key": true, "access_key": true, "secret_key": true,
	"credential_secret": true, "inline_password": true,
}

func isInlineCredentialKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	if lower == "credential_id" {
		return false
	}
	return inlineCredentialKeys[lower] || strings.Contains(lower, "password") ||
		strings.Contains(lower, "secret") || strings.Contains(lower, "token") ||
		strings.Contains(lower, "credential") || strings.Contains(lower, "private_key")
}

// decodeInput validates the JSON envelope. Malformed input and inline
// credential material fail closed with an explicit degraded envelope; raw
// input text is never included in the returned output.
func decodeInput(raw []byte, now time.Time) (Input, *Output, bool) {
	observedAt := now.UTC().Format(time.RFC3339)
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		out := degradedOutput(StatusMalformed, observedAt, "malformed_input")
		return Input{}, &out, false
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &top); err != nil || top == nil {
		out := degradedOutput(StatusMalformed, observedAt, "malformed_input")
		return Input{}, &out, false
	}
	for key := range top {
		if isInlineCredentialKey(key) {
			out := degradedOutput(StatusForbidden, observedAt, "inline_credential_rejected")
			return Input{}, &out, false
		}
	}
	if rawObserved, ok := top["observed"]; ok {
		observedText := bytes.TrimSpace(rawObserved)
		if len(observedText) > 0 && !bytes.Equal(observedText, []byte("null")) {
			var probe map[string]json.RawMessage
			if err := json.Unmarshal(observedText, &probe); err != nil || probe == nil {
				out := degradedOutput(StatusMalformed, observedAt, "malformed_observed")
				return Input{}, &out, false
			}
			for _, value := range probe {
				var text string
				if err := json.Unmarshal(value, &text); err != nil {
					out := degradedOutput(StatusMalformed, observedAt, "malformed_observed")
					return Input{}, &out, false
				}
			}
		}
	}
	var input Input
	if err := json.Unmarshal(trimmed, &input); err != nil {
		out := degradedOutput(StatusMalformed, observedAt, "malformed_input")
		return Input{}, &out, false
	}
	return input, nil, true
}

// Handle executes the net inventory capability. Progress is reported at start,
// key stages and end. Only the normalized Output leaves the handler.
func (h *Handler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h == nil {
		return capapi.Result{}, errors.New("net inventory: handler is nil")
	}
	request.Report(0, "net inventory start")
	now := time.Now().UTC()
	input, degraded, ok := decodeInput(request.Input, now)
	if !ok {
		request.Report(100, "net inventory degraded")
		return capapi.Result{
			Output:    *degraded,
			Summary:   "net inventory status=" + degraded.Status,
			Artifacts: []string{},
		}, nil
	}
	if err := ctx.Err(); err != nil {
		return capapi.Result{}, fmt.Errorf("net inventory: %w", err)
	}
	request.Report(25, "observation decoded")
	if strings.TrimSpace(input.ObservedAt) == "" {
		input.ObservedAt = now.Format(time.RFC3339)
	}
	output := Parse(input)
	request.Report(80, "observation normalized")
	request.Report(100, "net inventory done")
	return capapi.Result{
		Output:    output,
		Summary:   fmt.Sprintf("net inventory status=%s objects=%d relations=%d evidence=%d", output.Status, len(output.Objects), len(output.Relations), len(output.Evidence)),
		Artifacts: []string{},
	}, nil
}
