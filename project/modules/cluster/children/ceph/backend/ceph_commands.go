package ceph

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
)

// CommandResult is the bounded output of one whitelisted local command.
type CommandResult struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner executes one whitelisted read-only Ceph command.
type Runner interface {
	Run(ctx context.Context, argv ...string) (CommandResult, error)
}

type commandSpec struct {
	name string
	argv []string
}

// commandCatalog is the complete fixed read-only command whitelist.
var commandCatalog = []commandSpec{
	{name: "ceph -s --format json", argv: []string{"ceph", "-s", "--format", "json"}},
	{name: "ceph versions --format json", argv: []string{"ceph", "versions", "--format", "json"}},
	{name: "ceph osd tree --format json", argv: []string{"ceph", "osd", "tree", "--format", "json"}},
	{name: "ceph osd metadata --format json", argv: []string{"ceph", "osd", "metadata", "--format", "json"}},
	{name: "ceph pg stat --format json", argv: []string{"ceph", "pg", "stat", "--format", "json"}},
	{name: "ceph df --format json", argv: []string{"ceph", "df", "--format", "json"}},
	{name: "radosgw-admin --version", argv: []string{"radosgw-admin", "--version"}},
}

// AllowedCommands returns the fixed whitelist as display strings.
func AllowedCommands() []string {
	commands := make([]string, 0, len(commandCatalog))
	for _, spec := range commandCatalog {
		commands = append(commands, spec.name)
	}
	return commands
}

func commandIndex(argv []string) int {
	for index, spec := range commandCatalog {
		if len(spec.argv) != len(argv) {
			continue
		}
		matches := true
		for i := range argv {
			if argv[i] != spec.argv[i] {
				matches = false
				break
			}
		}
		if matches {
			return index
		}
	}
	return -1
}

// ValidateCommand rejects every command outside the exact read-only whitelist.
func ValidateCommand(argv []string) error {
	if commandIndex(argv) < 0 {
		return errors.New("ceph inventory: command not allowed")
	}
	return nil
}

// ExecRunner executes whitelisted commands directly without a shell.
type ExecRunner struct{}

// Run executes one whitelisted command and captures stdout/stderr separately.
func (ExecRunner) Run(ctx context.Context, argv ...string) (CommandResult, error) {
	if err := ValidateCommand(argv); err != nil {
		return CommandResult{ExitCode: -1}, err
	}
	command := exec.CommandContext(ctx, argv[0], argv[1:]...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	result := CommandResult{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if err == nil {
		return result, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
		return result, nil
	}
	result.ExitCode = -1
	return result, err
}
