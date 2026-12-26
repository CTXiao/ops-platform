package backend

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"regexp"
	"strings"
)

// Sentinel errors returned by runners. Only these fixed categories are ever
// mapped to output; raw stderr/stdout is never emitted.
var (
	ErrForbidden         = errors.New("virt: forbidden")
	ErrUnavailable       = errors.New("virt: unavailable")
	ErrTimeout           = errors.New("virt: timeout")
	ErrUnsupported       = errors.New("virt: unsupported")
	ErrMalformed         = errors.New("virt: malformed")
	ErrCommandNotAllowed = errors.New("virt: read-only command not allowed")
)

// ReadOnlyVerbs is the fixed libvirt query whitelist. Every handler query goes
// through IsReadOnlyCommand before reaching any runner.
var ReadOnlyVerbs = []string{"version", "nodeinfo", "list", "dominfo", "domstats", "domblklist", "domblkinfo", "domiflist"}

var diskTargetRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// CommandRunner executes one whitelisted read-only query and returns raw
// bytes only in memory. Tests inject a synthetic runner.
type CommandRunner interface {
	Run(ctx context.Context, args ...string) ([]byte, error)
}

// ExecRunner runs read-only virsh queries without a shell. All other verbs are
// rejected before any process is started.
type ExecRunner struct {
	Binary string
}

// Run implements CommandRunner.
func (r ExecRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	if !IsReadOnlyCommand(args) {
		return nil, ErrCommandNotAllowed
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, ErrTimeout
	}
	if ctx.Err() != nil {
		return nil, ErrUnavailable
	}
	binary := strings.TrimSpace(r.Binary)
	if binary == "" {
		binary = "virsh"
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, ErrTimeout
		}
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return nil, ErrUnavailable
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, classifyStderr(stderr.String())
		}
		return nil, ErrUnavailable
	}
	return stdout.Bytes(), nil
}

// classifyStderr maps local stderr text to a fixed category without retaining
// or emitting the original text.
func classifyStderr(text string) error {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "permission denied"), strings.Contains(lower, "not authorized"), strings.Contains(lower, "access denied"), strings.Contains(lower, "authentication failed"), strings.Contains(lower, "operation not permitted"):
		return ErrForbidden
	case strings.Contains(lower, "not supported"), strings.Contains(lower, "unsupported"), strings.Contains(lower, "unknown command"), strings.Contains(lower, "no such method"):
		return ErrUnsupported
	case strings.Contains(lower, "timed out"), strings.Contains(lower, "timeout"):
		return ErrTimeout
	default:
		return ErrUnavailable
	}
}

func safeDomainArg(value string) bool {
	if value == "" || len(value) > 1024 || strings.HasPrefix(value, "-") {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func safeDiskTarget(value string) bool {
	return diskTargetRE.MatchString(value)
}

// IsReadOnlyCommand is the single command whitelist shared by the handler and
// ExecRunner. Any mutating verb, unknown verb, option-like domain name or
// unexpected argument shape fails closed.
func IsReadOnlyCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "version", "nodeinfo":
		return len(args) == 1
	case "list":
		return len(args) == 2 && args[1] == "--all"
	case "dominfo", "domstats", "domiflist":
		return len(args) == 2 && safeDomainArg(args[1])
	case "domblklist":
		return len(args) == 3 && args[2] == "--details" && safeDomainArg(args[1])
	case "domblkinfo":
		return len(args) == 3 && safeDomainArg(args[1]) && safeDiskTarget(args[2])
	default:
		return false
	}
}

// IsReadOnlyVerb reports whether verb is in the fixed query whitelist.
func IsReadOnlyVerb(verb string) bool {
	for _, allowed := range ReadOnlyVerbs {
		if verb == allowed {
			return true
		}
	}
	return false
}
