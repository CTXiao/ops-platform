package backend

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// CapabilityTopology is the Redis read-only topology capability ID.
const CapabilityTopology = "service.redis.topology"

// ErrAuthFailed means the server rejected the supplied credential. Callers must
// stop immediately: no retry, no alternate password and no alternate target.
var ErrAuthFailed = errors.New("redis authentication failed")

// ErrAuthRequired means the server requires authentication before the command.
var ErrAuthRequired = errors.New("redis authentication required")

// ErrUnsupported means a command or reply feature is outside the read-only contract.
var ErrUnsupported = errors.New("redis operation unsupported")

// ErrRemoteError is a generic server-side error whose raw text is never exposed.
var ErrRemoteError = errors.New("redis remote error")

// ErrMalformedReply means the reply could not be decoded structurally.
var ErrMalformedReply = errors.New("redis malformed reply")

// ErrReplyTooLarge means a reply exceeded the configured output bound.
var ErrReplyTooLarge = errors.New("redis reply too large")

// Command is one fixed read-only Redis command. Arguments are never accepted
// from raw user command lines; they are built by this package.
type Command struct {
	Name string
	Args []string
}

// Key is the normalized snapshot lookup key, for example "info replication".
func (c Command) Key() string {
	parts := []string{strings.ToLower(strings.TrimSpace(c.Name))}
	for _, arg := range c.Args {
		parts = append(parts, strings.ToLower(strings.TrimSpace(arg)))
	}
	return strings.Join(parts, " ")
}

// String is always safe for logs, evidence and errors: AUTH material is redacted.
func (c Command) String() string {
	name := strings.ToUpper(strings.TrimSpace(c.Name))
	if name == "AUTH" {
		return "AUTH ***"
	}
	parts := append([]string{name}, c.Args...)
	return strings.Join(parts, " ")
}

var (
	masterNameRE = regexp.MustCompile("^[A-Za-z0-9_.:-]{1,128}$")
	infoSections = map[string]bool{
		"server":      true,
		"replication": true,
		"keyspace":    true,
		"cluster":     true,
	}
	sentinelReadSubcommands = map[string]bool{
		"master":                  true,
		"replicas":                true,
		"sentinels":               true,
		"get-master-addr-by-name": true,
	}
	clusterReadSubcommands = map[string]bool{
		"info":  true,
		"nodes": true,
		"slots": true,
	}
)

// ValidateReadCommand accepts only the fixed read-only whitelist. AUTH is never
// a readable command; it is constructed exclusively by BuildAuthCommand.
func ValidateReadCommand(command Command) error {
	name := strings.ToUpper(strings.TrimSpace(command.Name))
	if name == "" || name != command.Name && strings.TrimSpace(command.Name) != name {
		return ErrUnsupported
	}
	if name == "AUTH" {
		return ErrUnsupported
	}
	for _, arg := range command.Args {
		if strings.ContainsAny(arg, "\r\n\x00") {
			return ErrUnsupported
		}
	}
	switch name {
	case "PING":
		if len(command.Args) != 0 {
			return ErrUnsupported
		}
		return nil
	case "ROLE":
		if len(command.Args) != 0 {
			return ErrUnsupported
		}
		return nil
	case "INFO":
		if len(command.Args) == 0 || len(command.Args) > len(infoSections) {
			return ErrUnsupported
		}
		seen := map[string]bool{}
		for _, section := range command.Args {
			key := strings.ToLower(strings.TrimSpace(section))
			if !infoSections[key] || seen[key] {
				return ErrUnsupported
			}
			seen[key] = true
		}
		return nil
	case "SENTINEL":
		if len(command.Args) != 2 {
			return ErrUnsupported
		}
		sub := strings.ToLower(strings.TrimSpace(command.Args[0]))
		if !sentinelReadSubcommands[sub] {
			return ErrUnsupported
		}
		if !ValidMasterName(command.Args[1]) {
			return ErrUnsupported
		}
		return nil
	case "CLUSTER":
		if len(command.Args) != 1 {
			return ErrUnsupported
		}
		if !clusterReadSubcommands[strings.ToLower(strings.TrimSpace(command.Args[0]))] {
			return ErrUnsupported
		}
		return nil
	default:
		return ErrUnsupported
	}
}

// ValidMasterName bounds the sentinel master name to a safe token.
func ValidMasterName(name string) bool {
	return masterNameRE.MatchString(strings.TrimSpace(name))
}

// BuildAuthCommand builds the only AUTH form accepted at the credential
// boundary. The returned value is never logged with its arguments.
func BuildAuthCommand(username, password string) (Command, error) {
	if password == "" {
		return Command{}, ErrAuthFailed
	}
	if strings.ContainsAny(password, "\r\n\x00") {
		return Command{}, ErrAuthFailed
	}
	if username != "" {
		if strings.ContainsAny(username, "\r\n\x00") {
			return Command{}, ErrAuthFailed
		}
		return Command{Name: "AUTH", Args: []string{username, password}}, nil
	}
	return Command{Name: "AUTH", Args: []string{password}}, nil
}

// ValidateAuthCommand checks that a boundary command is a well-formed AUTH.
func ValidateAuthCommand(command Command) error {
	if !strings.EqualFold(strings.TrimSpace(command.Name), "AUTH") {
		return ErrUnsupported
	}
	if len(command.Args) < 1 || len(command.Args) > 2 || command.Args[len(command.Args)-1] == "" {
		return ErrUnsupported
	}
	for _, arg := range command.Args {
		if strings.ContainsAny(arg, "\r\n\x00") {
			return ErrUnsupported
		}
	}
	return nil
}

func infoCommand(section string) (Command, error) {
	cmd := Command{Name: "INFO", Args: []string{strings.ToLower(section)}}
	return cmd, ValidateReadCommand(cmd)
}

func sentinelCommand(subcommand, masterName string) (Command, error) {
	cmd := Command{Name: "SENTINEL", Args: []string{strings.ToLower(subcommand), masterName}}
	return cmd, ValidateReadCommand(cmd)
}

func clusterCommand(subcommand string) (Command, error) {
	cmd := Command{Name: "CLUSTER", Args: []string{strings.ToUpper(subcommand)}}
	return cmd, ValidateReadCommand(cmd)
}

func pingCommand() Command { return Command{Name: "PING"} }
func roleCommand() Command { return Command{Name: "ROLE"} }

// SuggestedReadOnlyCommands returns the fixed internal sequences used by the
// handler. It exists so tests can prove the whitelist stays read-only.
func SuggestedReadOnlyCommands(mode, masterName string) ([]Command, error) {
	var list []Command
	add := func(cmd Command, err error) error {
		if err != nil {
			return err
		}
		list = append(list, cmd)
		return nil
	}
	if err := add(pingCommand(), ValidateReadCommand(pingCommand())); err != nil {
		return nil, err
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "standalone":
		if err := add(roleCommand(), ValidateReadCommand(roleCommand())); err != nil {
			return nil, err
		}
		for _, section := range []string{"server", "replication", "keyspace"} {
			cmd, err := infoCommand(section)
			if err != nil {
				return nil, err
			}
			list = append(list, cmd)
		}
	case "cluster":
		for _, section := range []string{"server", "cluster"} {
			cmd, err := infoCommand(section)
			if err != nil {
				return nil, err
			}
			list = append(list, cmd)
		}
		for _, sub := range []string{"info", "nodes"} {
			cmd, err := clusterCommand(sub)
			if err != nil {
				return nil, err
			}
			list = append(list, cmd)
		}
	case "sentinel":
		if err := add(roleCommand(), ValidateReadCommand(roleCommand())); err != nil {
			return nil, err
		}
		serverCmd, err := infoCommand("server")
		if err != nil {
			return nil, err
		}
		list = append(list, serverCmd)
		for _, sub := range []string{"master", "replicas", "sentinels", "get-master-addr-by-name"} {
			cmd, err := sentinelCommand(sub, masterName)
			if err != nil {
				return nil, err
			}
			list = append(list, cmd)
		}
	default:
		return nil, fmt.Errorf("%w: unknown mode", ErrUnsupported)
	}
	return list, nil
}
