package ceph

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"regexp"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	defaultTimeoutMS = 15000
	hardTimeoutMS    = 60000
	defaultMaxBytes  = int64(8 << 20)
	hardMaxBytes     = int64(16 << 20)
)

var (
	sourceLabelRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	projectIDRE   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)
)

// Snapshot is one control plane observation made of whitelisted command outputs.
type Snapshot struct {
	Source     string
	ObservedAt time.Time
	Records    []CommandRecord
	Missing    []MissingObservation
}

// CommandRecord is the captured result of one executed whitelisted command.
type CommandRecord struct {
	Command  string
	Stdout   []byte
	Stderr   []byte
	ExitCode int
	Failure  string
}

// InventoryHandler collects a read-only Ceph snapshot and normalizes it.
type InventoryHandler struct {
	Runner Runner
	Now    func() time.Time
}

// NewInventoryHandler builds a handler around an explicitly injected read-only
// runner. Tests and explicitly bound deployments may inject a runner; the
// default production registration never constructs ExecRunner.
func NewInventoryHandler(runner Runner) *InventoryHandler {
	return &InventoryHandler{Runner: runner, Now: func() time.Time { return time.Now().UTC() }}
}

// NewBoundInventoryHandler is the production default until a server-bound
// project/target read-only runner is integrated. It has no host runner and
// therefore fails closed with target_binding_required instead of executing
// local ceph/radosgw-admin commands against the platform process environment.
func NewBoundInventoryHandler() *InventoryHandler {
	return &InventoryHandler{Now: func() time.Time { return time.Now().UTC() }}
}

func applyCollectLimits(input CollectInput) (CollectLimits, string) {
	if input.TimeoutMS < 0 || input.MaxBytes < 0 {
		return CollectLimits{}, "invalid_limits"
	}
	limits := CollectLimits{TimeoutMS: defaultTimeoutMS, MaxBytes: defaultMaxBytes}
	if input.TimeoutMS > 0 {
		limits.TimeoutMS = input.TimeoutMS
		if limits.TimeoutMS > hardTimeoutMS {
			limits.TimeoutMS = hardTimeoutMS
		}
	}
	if input.MaxBytes > 0 {
		limits.MaxBytes = input.MaxBytes
		if limits.MaxBytes > hardMaxBytes {
			limits.MaxBytes = hardMaxBytes
		}
	}
	return limits, ""
}

// Handle collects one fsid-scoped cluster snapshot. Complete observation returns
// status=ok. Degraded collection with an identified cluster returns
// status=partial; a fatal failure before fsid identification returns
// status=error with a classified *CollectError. A timeout after partial
// observation returns the partial result plus a DeadlineExceeded error.
func (h *InventoryHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	now := time.Now().UTC()
	if h != nil && h.Now != nil {
		now = h.Now().UTC()
	}
	empty := CollectResult{Clusters: []ClusterInventory{}, Evidence: []InventoryEvidence{}}
	fail := func(code string) (capapi.Result, error) {
		empty.Status = StatusError
		empty.Reason = code
		return capapi.Result{Output: empty, Summary: "ceph inventory status=error reason=" + code}, &CollectError{Code: code}
	}
	var input CollectInput
	if raw := strings.TrimSpace(string(request.Input)); raw != "" {
		if err := json.Unmarshal(request.Input, &input); err != nil {
			return fail("invalid_input")
		}
	}
	projectID := strings.TrimSpace(input.ProjectID)
	if projectID == "" {
		return fail("project_id_required")
	}
	if !projectIDRE.MatchString(projectID) {
		return fail("invalid_project_id")
	}
	limits, code := applyCollectLimits(input)
	empty.Limits = limits
	if code != "" {
		return fail(code)
	}
	source := strings.TrimSpace(input.Source)
	if source == "" {
		source = "ceph-cli"
	}
	if !sourceLabelRE.MatchString(source) {
		return fail("invalid_source")
	}
	// Production default has no host-bound runner: never execute local
	// ceph/radosgw-admin commands from a caller-controlled project request.
	if h == nil || h.Runner == nil {
		return fail("target_binding_required")
	}
	request.Report(5, "ceph inventory: bounded read-only collection")
	hctx, cancel := context.WithTimeout(ctx, time.Duration(limits.TimeoutMS)*time.Millisecond)
	defer cancel()
	snapshot, fatalCode, fatalCommand, cause := collectSnapshot(hctx, h.Runner, source, now, limits)
	result := MergeSnapshots([]Snapshot{snapshot})
	result.Limits = limits
	result.CollectedAt = now.Format(time.RFC3339)
	request.Report(90, "ceph inventory: normalized")

	if fatalCode != "" {
		if len(result.Clusters) > 0 {
			result.Status = StatusPartial
			result.Reason = fatalCode
			return capapi.Result{Output: result, Summary: "ceph inventory status=partial reason=" + fatalCode}, &CollectError{Code: fatalCode, Command: fatalCommand, cause: cause}
		}
		result.Status = StatusError
		result.Reason = fatalCode
		return capapi.Result{Output: result, Summary: "ceph inventory status=error reason=" + fatalCode}, &CollectError{Code: fatalCode, Command: fatalCommand, cause: cause}
	}
	if result.Status == StatusError {
		command := fatalCommandFromMissing(result.Missing)
		return capapi.Result{Output: result, Summary: "ceph inventory status=error reason=" + result.Reason}, &CollectError{Code: result.Reason, Command: command}
	}
	return capapi.Result{Output: result, Summary: "ceph inventory status=" + result.Status + " reason=" + result.Reason + " clusters=" + itoa(len(result.Clusters))}, nil
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	var digits [20]byte
	index := len(digits)
	for value > 0 {
		index--
		digits[index] = byte('0' + value%10)
		value /= 10
	}
	if negative {
		index--
		digits[index] = '-'
	}
	return string(digits[index:])
}

func fatalCommandFromMissing(missing []MissingObservation) string {
	for _, item := range missing {
		if item.Reason != "not_observed" {
			return item.Command
		}
	}
	if len(missing) > 0 {
		return missing[0].Command
	}
	return ""
}

// collectSnapshot runs each whitelisted command at most once with an overall
// timeout and byte budget. Raw output stays in transient Snapshot records only.
func collectSnapshot(ctx context.Context, runner Runner, source string, observedAt time.Time, limits CollectLimits) (Snapshot, string, string, error) {
	snapshot := Snapshot{Source: source, ObservedAt: observedAt}
	used := int64(0)
	fatalCode, fatalCommand := "", ""
	var fatalCause error
	for index, spec := range commandCatalog {
		if fatalCode != "" {
			snapshot.Missing = append(snapshot.Missing, MissingObservation{Command: spec.name, Reason: skippedReason(fatalCode)})
			continue
		}
		if code, cause := contextFailure(ctx); code != "" {
			fatalCode, fatalCommand, fatalCause = code, spec.name, cause
			snapshot.Missing = append(snapshot.Missing, MissingObservation{Command: spec.name, Reason: skippedReason(code)})
			continue
		}
		result, err := runner.Run(ctx, spec.argv...)
		if err != nil {
			code := classifyRunnerError(err, ctx)
			switch code {
			case "timeout", "cancelled":
				fatalCode, fatalCommand, fatalCause = code, spec.name, causeForCode(code, ctx)
				snapshot.Missing = append(snapshot.Missing, MissingObservation{Command: spec.name, Reason: skippedReason(code)})
				continue
			default:
				snapshot.Records = append(snapshot.Records, CommandRecord{Command: spec.name, ExitCode: -1, Failure: code})
				if index == 0 {
					fatalCode, fatalCommand = code, spec.name
				}
				continue
			}
		}
		if code, cause := contextFailure(ctx); code != "" {
			fatalCode, fatalCommand, fatalCause = code, spec.name, cause
			snapshot.Missing = append(snapshot.Missing, MissingObservation{Command: spec.name, Reason: skippedReason(code)})
			continue
		}
		rawBytes := int64(len(result.Stdout) + len(result.Stderr))
		if rawBytes > limits.MaxBytes-used {
			snapshot.Records = append(snapshot.Records, CommandRecord{Command: spec.name, ExitCode: -1, Failure: "size_limit"})
			fatalCode, fatalCommand = "size_limit", spec.name
			continue
		}
		used += rawBytes
		record := CommandRecord{Command: spec.name, Stdout: append([]byte(nil), result.Stdout...), Stderr: append([]byte(nil), result.Stderr...), ExitCode: result.ExitCode}
		snapshot.Records = append(snapshot.Records, record)
		if index == 0 {
			if code := recordFailureCode(record); code != "" {
				fatalCode, fatalCommand = code, spec.name
			}
		}
	}
	return snapshot, fatalCode, fatalCommand, fatalCause
}

func skippedReason(code string) string {
	switch code {
	case "timeout", "cancelled", "size_limit":
		return code
	}
	return "skipped_" + code
}

func contextFailure(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "timeout", context.DeadlineExceeded
		}
		return "cancelled", context.Canceled
	}
	return "", nil
}

func causeForCode(code string, ctx context.Context) error {
	switch code {
	case "timeout":
		return context.DeadlineExceeded
	case "cancelled":
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		return context.Canceled
	}
	return nil
}

// recordFailureCode checks exit status and stderr together. rc=0 with an error
// on stderr is never treated as success.
func recordFailureCode(record CommandRecord) string {
	if record.Failure != "" {
		return record.Failure
	}
	if record.ExitCode != 0 {
		return classifyStderr(record.Stderr, record.ExitCode)
	}
	if strings.TrimSpace(string(record.Stderr)) != "" {
		return classifyStderr(record.Stderr, 0)
	}
	return ""
}

func classifyStderr(stderr []byte, exitCode int) string {
	lower := strings.ToLower(string(stderr))
	switch {
	case strings.Contains(lower, "error reading config"), strings.Contains(lower, "unable to read config"), strings.Contains(lower, "unable to parse config"), strings.Contains(lower, "config file"), strings.Contains(lower, "ceph.conf"), strings.Contains(lower, "keyring"):
		return "config_unreadable"
	case strings.Contains(lower, "permission denied"), strings.Contains(lower, "eacces"), strings.Contains(lower, "access denied"), strings.Contains(lower, "operation not permitted"), strings.Contains(lower, "(13)"):
		return "permission_denied"
	case strings.Contains(lower, "timed out"), strings.Contains(lower, "timeout"), strings.Contains(lower, "deadline exceeded"):
		return "timeout"
	case strings.Contains(lower, "connection refused"), strings.Contains(lower, "unable to connect"), strings.Contains(lower, "connection failed"), strings.Contains(lower, "no route to host"), strings.Contains(lower, "unable to find any monitors"):
		return "unreachable"
	case strings.Contains(lower, "no such file or directory"), strings.Contains(lower, "not found"):
		return "config_unreadable"
	}
	if exitCode != 0 {
		return "command_failed"
	}
	return "stderr_error"
}

func classifyRunnerError(err error, ctx context.Context) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "command_missing"
	}
	if ctx != nil && ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "timeout"
		}
		return "cancelled"
	}
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "executable file not found"), strings.Contains(lower, "command not found"):
		return "command_missing"
	case strings.Contains(lower, "deadline exceeded"), strings.Contains(lower, "timed out"):
		return "timeout"
	case strings.Contains(lower, "context canceled"):
		return "cancelled"
	}
	return "runner_error"
}
