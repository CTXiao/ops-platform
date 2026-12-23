// Package backend implements the MySQL multi-instance inventory capability.
package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
)

// CapabilityInventory is the MySQL inventory capability ID.
const CapabilityInventory = "service.mysql.inventory"

// Runner executes one mysql or mysqladmin invocation. Implementations must
// pass the password via MYSQL_PWD or a temporary defaults-extra-file, never
// as a command-line argument.
type Runner interface {
	Run(ctx context.Context, binary string, args ...string) ([]byte, error)
}

// ExecRunner runs the real mysql/mysqladmin binaries.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, binary string, args ...string) ([]byte, error) {
	if binary != "mysql" && binary != "mysqladmin" {
		return nil, fmt.Errorf("mysql: unsupported binary %q", binary)
	}
	commandArgs := append([]string(nil), args...)
	env := os.Environ()
	if strings.TrimSpace(os.Getenv("MYSQL_PWD")) == "" {
		password := os.Getenv("MYSQL_PASSWORD")
		if strings.TrimSpace(password) == "" {
			return nil, fmt.Errorf("mysql: MYSQL_PWD or MYSQL_PASSWORD is required")
		}
		path, err := writeDefaultsFile(password)
		if err != nil {
			return nil, err
		}
		defer func() { _ = os.Remove(path) }()
		commandArgs = append([]string{"--defaults-extra-file=" + path}, commandArgs...)
	}
	command := exec.CommandContext(ctx, binary, commandArgs...)
	command.Env = env
	output, err := command.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("%s %s: %w: %s", binary, strings.Join(commandArgs, " "), err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("%s %s: %w", binary, strings.Join(commandArgs, " "), err)
	}
	return output, nil
}

// writeDefaultsFile creates a 0600 MySQL option file. The caller must remove it.
func writeDefaultsFile(password string) (string, error) {
	file, err := os.CreateTemp("", "ops-mysql-*.cnf")
	if err != nil {
		return "", fmt.Errorf("mysql: create credentials file: %w", err)
	}
	path := file.Name()
	cleanup := func() { _ = file.Close(); _ = os.Remove(path) }
	if err := file.Chmod(0o600); err != nil {
		cleanup()
		return "", fmt.Errorf("mysql: chmod credentials file: %w", err)
	}
	content := "[client]\npassword=\"" + escapeOptionValue(password) + "\"\n"
	if _, err := file.WriteString(content); err != nil {
		cleanup()
		return "", fmt.Errorf("mysql: write credentials file: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("mysql: close credentials file: %w", err)
	}
	return path, nil
}

func escapeOptionValue(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\r", "\\r")
	return replacer.Replace(value)
}

// Input is one MySQL instance connection.
type Input struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	User string `json:"user"`
}

// Instance is the normalized inventory record.
type Instance struct {
	InstanceID     string            `json:"instance_id"`
	Host           string            `json:"host"`
	Port           int               `json:"port"`
	Version        string            `json:"version"`
	Connections    int               `json:"connections"`
	MaxConnections int               `json:"max_connections"`
	Variables      map[string]string `json:"variables"`
	CollectedAt    time.Time         `json:"collected_at"`
}

// Inventory is the capability output.
type Inventory struct {
	Instances []Instance `json:"instances"`
}

// InventoryHandler runs mysql --batch queries and mysqladmin status.
type InventoryHandler struct {
	Runner  Runner
	Storage storage.Store
}

func NewInventoryHandler(runner Runner, objectStore ...storage.Store) *InventoryHandler {
	handler := &InventoryHandler{Runner: runner}
	if len(objectStore) > 0 {
		handler.Storage = objectStore[0]
	}
	return handler
}

func (h *InventoryHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Runner == nil {
		return capapi.Result{}, fmt.Errorf("mysql inventory: runner is nil")
	}
	if !hasCredential() {
		return capapi.Result{}, fmt.Errorf("mysql inventory: MYSQL_PWD or MYSQL_PASSWORD is required")
	}
	if len(bytes.TrimSpace(request.Input)) == 0 {
		return capapi.Result{}, fmt.Errorf("mysql inventory: input is required")
	}
	var input Input
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, fmt.Errorf("mysql inventory: invalid input: %w", err)
	}
	input.Host = strings.TrimSpace(input.Host)
	input.User = strings.TrimSpace(input.User)
	if input.Host == "" {
		return capapi.Result{}, fmt.Errorf("mysql inventory: host is required")
	}
	if input.Port == 0 {
		input.Port = 3306
	}
	if input.Port < 1 || input.Port > 65535 {
		return capapi.Result{}, fmt.Errorf("mysql inventory: port must be between 1 and 65535")
	}
	if input.User == "" {
		input.User = "root"
	}
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	request.Report(5, "mysql inventory start")
	versionOutput, err := h.Runner.Run(ctx, "mysql", mysqlArgs(input, "SELECT VERSION(), @@port, @@hostname")...)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("mysql inventory version: %w", err)
	}
	request.Report(35, "mysql version collected")
	statusOutput, err := h.Runner.Run(ctx, "mysqladmin", mysqlAdminArgs(input)...)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("mysql inventory status: %w", err)
	}
	request.Report(70, "mysql status collected")
	variableOutput, err := h.Runner.Run(ctx, "mysql", mysqlArgs(input, "SHOW GLOBAL VARIABLES WHERE Variable_name IN ('max_connections','version_comment','wait_timeout')")...)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("mysql inventory variables: %w", err)
	}
	version, port := parseVersion(string(versionOutput), input.Port)
	variables := parseVariables(string(variableOutput))
	instance := Instance{
		InstanceID:     fmt.Sprintf("%s:%d", input.Host, port),
		Host:           input.Host,
		Port:           port,
		Version:        version,
		Connections:    parseThreads(string(statusOutput)),
		MaxConnections: parseInt(variables["max_connections"]),
		Variables:      variables,
		CollectedAt:    time.Now().UTC(),
	}
	request.Report(100, "mysql inventory done")
	summary := fmt.Sprintf("MySQL %s %s:%d connections=%d max=%d", instance.Version, instance.Host, instance.Port, instance.Connections, instance.MaxConnections)
	if err := h.persist(ctx, request, instance); err != nil {
		return capapi.Result{}, fmt.Errorf("mysql inventory persist: %w", err)
	}
	return capapi.Result{Output: Inventory{Instances: []Instance{instance}}, Summary: summary, Artifacts: []string{}}, nil
}

// persist writes the instance object keyed by host:port, per the module rule
// that a host may carry several instances.
func (h *InventoryHandler) persist(ctx context.Context, request capapi.Request, instance Instance) error {
	if h.Storage == nil {
		return nil
	}
	now := time.Now().UTC()
	if err := h.Storage.UpsertObjectType(ctx, storage.ObjectType{
		Name:        "mysql",
		DisplayName: "MySQL 实例",
		ModuleID:    "service.mysql",
		Source:      "module",
		CreatedAt:   now,
	}); err != nil {
		return err
	}
	return h.Storage.UpsertAsset(ctx, storage.Asset{
		ObjectType:      "mysql",
		Name:            instance.InstanceID,
		IdentityKey:     instance.InstanceID,
		IP:              instance.Host,
		Version:         instance.Version,
		Labels:          map[string]string{"port": strconv.Itoa(instance.Port), "source": "mysql"},
		LastExecutionID: request.ExecutionID,
		LastSeenAt:      now,
		CreatedAt:       now,
		UpdatedAt:       now,
	})
}

func hasCredential() bool {
	return strings.TrimSpace(os.Getenv("MYSQL_PWD")) != "" || strings.TrimSpace(os.Getenv("MYSQL_PASSWORD")) != ""
}

func mysqlArgs(input Input, query string) []string {
	return []string{
		"--batch", "--skip-column-names", "--connect-timeout=5",
		"--host=" + input.Host,
		"--port=" + strconv.Itoa(input.Port),
		"--user=" + input.User,
		"--execute=" + query,
	}
}

func mysqlAdminArgs(input Input) []string {
	return []string{
		"--connect-timeout=5",
		"--host=" + input.Host,
		"--port=" + strconv.Itoa(input.Port),
		"--user=" + input.User,
		"status",
	}
}

func parseVersion(output string, fallbackPort int) (string, int) {
	fields := strings.Split(strings.TrimSpace(output), "\t")
	version := ""
	port := fallbackPort
	if len(fields) > 0 {
		version = strings.TrimSpace(fields[0])
	}
	if len(fields) > 1 {
		if parsed, err := strconv.Atoi(strings.TrimSpace(fields[1])); err == nil && parsed > 0 {
			port = parsed
		}
	}
	return version, port
}

var threadsPattern = regexp.MustCompile(`Threads:[[:space:]]*([0-9]+)`)

func parseThreads(output string) int {
	match := threadsPattern.FindStringSubmatch(output)
	if len(match) != 2 {
		return 0
	}
	value, _ := strconv.Atoi(match[1])
	return value
}

func parseVariables(output string) map[string]string {
	variables := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		if name == "" {
			continue
		}
		variables[name] = strings.TrimSpace(parts[1])
	}
	return variables
}

func parseInt(value string) int {
	parsed, _ := strconv.Atoi(strings.TrimSpace(value))
	return parsed
}
