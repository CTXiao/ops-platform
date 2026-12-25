// Package recipe loads declarative collection recipes and executes them.
// The engine knows nothing about vendors or commands; all specifics live in
// the YAML file under the owning module.
package recipe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
)

// SpecVersion is the only accepted envelope version.
const SpecVersion = "recipe/v1"

// Recipe is the standard envelope. Everything outside extension is validated.
type Recipe struct {
	Spec      string               `yaml:"spec"`
	ID        string               `yaml:"id"`
	Version   int                  `yaml:"version"`
	AppliesTo map[string]any       `yaml:"applies_to"`
	Inputs    map[string]InputSpec `yaml:"inputs"`
	Steps     []Step               `yaml:"steps"`
	Emit      *Emit                `yaml:"emit"`
	Extension map[string]any       `yaml:"extension"`
}

// InputSpec declares one input and whether it is mandatory.
type InputSpec struct {
	Required bool   `yaml:"required"`
	Default  string `yaml:"default"`
}

// Step is one command with its parsing and filtering.
type Step struct {
	ID        string   `yaml:"id"`
	Title     string   `yaml:"title"`
	Run       string   `yaml:"run"`
	Parse     string   `yaml:"parse"`
	Separator string   `yaml:"separator"`
	Columns   []string `yaml:"columns"`
	Strip     *Strip   `yaml:"strip"`
	Drop      []Drop   `yaml:"drop"`
	Optional  bool     `yaml:"optional"`
}

// Strip removes noisy lines before parsing.
type Strip struct {
	LinesMatching []string `yaml:"lines_matching"`
}

// Drop removes parsed rows that match one of the declared conditions.
type Drop struct {
	Field  string   `yaml:"field"`
	Equals *string  `yaml:"equals"`
	In     []string `yaml:"in"`
	Empty  *bool    `yaml:"empty"`
}

// Emit maps collected fields onto one managed object.
type Emit struct {
	ObjectType  string            `yaml:"object_type"`
	DisplayName string            `yaml:"display_name"`
	ModuleID    string            `yaml:"module_id"`
	Identity    []string          `yaml:"identity"`
	Fields      map[string]string `yaml:"fields"`
	Summary     string            `yaml:"summary"`
}

var templateRE = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.]+)\s*\}\}`)

// LoadFile parses and validates one recipe file.
func LoadFile(path string) (*Recipe, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	var value Recipe
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := value.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &value, nil
}

// Validate enforces the standard envelope; extension is never inspected.
func (r *Recipe) Validate() error {
	if r.Spec != SpecVersion {
		return fmt.Errorf("spec must be %s, got %q", SpecVersion, r.Spec)
	}
	if strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("id is empty")
	}
	if r.Version < 1 {
		return fmt.Errorf("version must be >= 1")
	}
	if len(r.Steps) == 0 {
		return fmt.Errorf("steps must not be empty")
	}
	seen := map[string]bool{}
	for index, step := range r.Steps {
		if strings.TrimSpace(step.ID) == "" {
			return fmt.Errorf("steps[%d].id is empty", index)
		}
		if seen[step.ID] {
			return fmt.Errorf("step id %q is duplicated", step.ID)
		}
		seen[step.ID] = true
		if strings.TrimSpace(step.Run) == "" {
			return fmt.Errorf("step %q: run is empty", step.ID)
		}
		switch step.Parse {
		case "", "kv", "env", "text", "table", "json":
		default:
			return fmt.Errorf("step %q: parse must be kv, table or json", step.ID)
		}
		if step.Parse == "table" && (step.Separator == "" || len(step.Columns) == 0) {
			return fmt.Errorf("step %q: table parse needs separator and columns", step.ID)
		}
		for _, drop := range step.Drop {
			if strings.TrimSpace(drop.Field) == "" {
				return fmt.Errorf("step %q: drop.field is empty", step.ID)
			}
			if drop.Equals == nil && len(drop.In) == 0 && drop.Empty == nil {
				return fmt.Errorf("step %q: drop needs equals, in or empty", step.ID)
			}
		}
	}
	if r.Emit == nil {
		return nil
	}
	if strings.TrimSpace(r.Emit.ObjectType) == "" || strings.TrimSpace(r.Emit.DisplayName) == "" {
		return fmt.Errorf("emit needs object_type and display_name")
	}
	if len(r.Emit.Identity) == 0 {
		return fmt.Errorf("emit.identity must list at least one template")
	}
	for _, template := range r.Emit.Identity {
		if strings.TrimSpace(template) == "" {
			return fmt.Errorf("emit.identity contains an empty template")
		}
	}
	for field := range r.Emit.Fields {
		if !assetFields[field] && !strings.HasPrefix(field, "labels.") {
			return fmt.Errorf("emit.fields has unknown asset field %q", field)
		}
	}
	return nil
}

var assetFields = map[string]bool{
	"name": true, "ip": true, "cluster_id": true, "namespace": true,
	"pod_name": true, "service_name": true, "order_id": true,
	"vendor": true, "os": true, "version": true,
}

// Runner executes one shell command. Tests replace it.
type Runner interface {
	Run(ctx context.Context, command string, env map[string]string) ([]byte, error)
}

// ExecRunner runs commands through the platform shell.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, command string, env map[string]string) ([]byte, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	cmd.Env = os.Environ()
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("run %q: %w: %s", command, err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}

// Option configures a handler.
type Option func(*Handler)

// WithRunner replaces the command runner (tests).
func WithRunner(runner Runner) Option {
	return func(h *Handler) { h.runner = runner }
}

// WithArtifacts records raw step output through the platform sink.
func WithArtifacts(sink capapi.ArtifactSink) Option {
	return func(h *Handler) { h.artifacts = sink }
}

// Handler executes one recipe as a capability.
type Handler struct {
	recipe    *Recipe
	runner    Runner
	store     storage.Store
	artifacts capapi.ArtifactSink
}

// New loads a recipe from the module directory and returns its handler.
func New(resolver capapi.ModuleResolver, moduleID, file string, objectStore storage.Store, options ...Option) (*Handler, error) {
	if resolver == nil {
		return nil, fmt.Errorf("recipe: module resolver is not configured")
	}
	dir, err := resolver.Dir(moduleID)
	if err != nil {
		return nil, err
	}
	value, err := LoadFile(filepath.Join(dir, file))
	if err != nil {
		return nil, err
	}
	handler := &Handler{recipe: value, runner: ExecRunner{}, store: objectStore}
	for _, option := range options {
		option(handler)
	}
	return handler, nil
}

// Recipe exposes the loaded envelope (read-only).
func (h *Handler) Recipe() *Recipe { return h.recipe }

// Handle runs the recipe for one request and emits the object it declares.
func (h *Handler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	input := map[string]any{}
	if len(bytes.TrimSpace(request.Input)) > 0 {
		if err := json.Unmarshal(request.Input, &input); err != nil {
			return capapi.Result{}, fmt.Errorf("recipe %s: invalid input: %w", h.recipe.ID, err)
		}
	}
	env, err := h.inputEnv(input)
	if err != nil {
		return capapi.Result{}, err
	}
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	scope := map[string]any{"input": input, "steps": map[string]any{}}
	steps := scope["steps"].(map[string]any)
	outputs := map[string]any{}
	for index, step := range h.recipe.Steps {
		title := step.Title
		if title == "" {
			title = step.ID
		}
		request.Report((index*90)/len(h.recipe.Steps)+1, title)
		raw, runErr := h.runner.Run(ctx, step.Run, env)
		if runErr != nil {
			if step.Optional {
				steps[step.ID] = map[string]any{}
				outputs[step.ID] = map[string]any{"error": runErr.Error()}
				continue
			}
			return capapi.Result{}, classify(runErr)
		}
		if h.artifacts != nil {
			if _, err := h.artifacts.WriteArtifact(ctx, capapi.ArtifactRecord{
				ExecutionID:  request.ExecutionID,
				ActionID:     request.ActionID,
				ModuleID:     request.ModuleID,
				CapabilityID: request.CapabilityID,
				Name:         step.ID,
				Content:      raw,
			}); err != nil {
				return capapi.Result{}, fmt.Errorf("artifact: step %s: %w", step.ID, err)
			}
		}
		parsed, parseErr := parseStep(step, string(raw))
		if parseErr != nil {
			if step.Optional {
				steps[step.ID] = map[string]any{}
				outputs[step.ID] = map[string]any{"error": parseErr.Error()}
				continue
			}
			return capapi.Result{}, fmt.Errorf("parse: step %s: %w", step.ID, parseErr)
		}
		steps[step.ID] = parsed
		outputs[step.ID] = parsed
	}
	summary := h.recipe.ID + " ok"
	if h.recipe.Emit != nil {
		summary = resolveTemplate(h.recipe.Emit.Summary, scope)
		if _, emitErr := h.emit(ctx, request, scope); emitErr != nil {
			return capapi.Result{}, emitErr
		}
	}
	request.Report(100, "recipe done")
	return capapi.Result{Output: outputs, Summary: summary, Artifacts: []string{}}, nil
}

func (h *Handler) inputEnv(input map[string]any) (map[string]string, error) {
	env := map[string]string{}
	for name, spec := range h.recipe.Inputs {
		value := strings.TrimSpace(fmt.Sprint(input[name]))
		if value == "" || value == "<nil>" {
			value = spec.Default
		}
		if spec.Required && value == "" {
			return nil, fmt.Errorf("recipe %s: input %q is required", h.recipe.ID, name)
		}
		if value != "" {
			env["OPS_INPUT_"+strings.ToUpper(name)] = value
		}
	}
	// Inputs without a declared spec are still exported; the recipe decides.
	for name, value := range input {
		key := "OPS_INPUT_" + strings.ToUpper(name)
		if _, exists := env[key]; exists {
			continue
		}
		text := strings.TrimSpace(fmt.Sprint(value))
		if text != "" && text != "<nil>" {
			env[key] = text
		}
	}
	return env, nil
}

func classify(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
		return fmt.Errorf("timeout: %w", err)
	}
	return fmt.Errorf("transport: %w", err)
}

func parseStep(step Step, raw string) (map[string]any, error) {
	lines := strings.Split(raw, "\n")
	if step.Strip != nil {
		filtered := make([]string, 0, len(lines))
		for _, line := range lines {
			drop := false
			for _, pattern := range step.Strip.LinesMatching {
				matched, err := regexp.MatchString(pattern, line)
				if err != nil {
					return nil, fmt.Errorf("strip pattern %q: %w", pattern, err)
				}
				if matched {
					drop = true
					break
				}
			}
			if !drop {
				filtered = append(filtered, line)
			}
		}
		lines = filtered
	}
	switch step.Parse {
	case "", "kv":
		values := map[string]any{}
		for _, line := range lines {
			key, value, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			key = strings.ToLower(strings.TrimSpace(key))
			value = strings.TrimSpace(value)
			if key == "" || value == "" {
				continue
			}
			values[strings.ReplaceAll(key, " ", "_")] = value
		}
		return values, nil
	case "env":
		values := map[string]any{}
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			key, value, ok := strings.Cut(trimmed, "=")
			if !ok {
				continue
			}
			key = strings.ToLower(strings.TrimSpace(key))
			value = strings.Trim(strings.TrimSpace(value), "\"'")
			if key == "" {
				continue
			}
			values[key] = value
		}
		return values, nil
	case "text":
		return map[string]any{"value": strings.TrimSpace(raw)}, nil
	case "table":
		rows := make([]map[string]any, 0, len(lines))
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			cells := strings.Split(line, step.Separator)
			row := map[string]any{}
			empty := true
			for index, column := range step.Columns {
				if index >= len(cells) {
					row[column] = ""
					continue
				}
				cell := strings.TrimSpace(cells[index])
				row[column] = cell
				if cell != "" {
					empty = false
				}
			}
			if empty {
				continue
			}
			if dropped(step.Drop, row) {
				continue
			}
			rows = append(rows, row)
		}
		result := map[string]any{"rows": rows, "count": len(rows)}
		if len(rows) > 0 {
			for key, value := range rows[0] {
				result[key] = value
			}
		}
		return result, nil
	case "json":
		var value map[string]any
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			return nil, err
		}
		return value, nil
	}
	return nil, fmt.Errorf("unsupported parse %q", step.Parse)
}

func dropped(rules []Drop, row map[string]any) bool {
	for _, rule := range rules {
		value, _ := row[rule.Field]
		text := strings.TrimSpace(fmt.Sprint(value))
		if rule.Empty != nil {
			if (*rule.Empty && text == "") || (!*rule.Empty && text != "") {
				return true
			}
		}
		if rule.Equals != nil && strings.EqualFold(text, strings.TrimSpace(*rule.Equals)) {
			return true
		}
		for _, candidate := range rule.In {
			if strings.EqualFold(text, strings.TrimSpace(candidate)) {
				return true
			}
		}
	}
	return false
}

func (h *Handler) emit(ctx context.Context, request capapi.Request, scope map[string]any) (string, error) {
	if h.store == nil {
		return "", nil
	}
	identity := ""
	for _, template := range h.recipe.Emit.Identity {
		if value := strings.TrimSpace(resolveTemplate(template, scope)); value != "" {
			identity = value
			break
		}
	}
	if identity == "" {
		return "", nil
	}
	now := time.Now().UTC()
	if err := h.store.UpsertObjectType(ctx, storage.ObjectType{
		Name:        h.recipe.Emit.ObjectType,
		DisplayName: h.recipe.Emit.DisplayName,
		ModuleID:    h.recipe.Emit.ModuleID,
		Source:      "module",
		CreatedAt:   now,
	}); err != nil {
		return "", err
	}
	asset := storage.Asset{
		ObjectType:      h.recipe.Emit.ObjectType,
		IdentityKey:     identity,
		Labels:          map[string]string{},
		LastExecutionID: request.ExecutionID,
		LastSeenAt:      now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	for field, template := range h.recipe.Emit.Fields {
		value := strings.TrimSpace(resolveTemplate(template, scope))
		if strings.HasPrefix(field, "labels.") {
			asset.Labels[strings.TrimPrefix(field, "labels.")] = value
			continue
		}
		switch field {
		case "name":
			asset.Name = value
		case "ip":
			asset.IP = value
		case "cluster_id":
			asset.ClusterID = value
		case "namespace":
			asset.Namespace = value
		case "pod_name":
			asset.PodName = value
		case "service_name":
			asset.ServiceName = value
		case "order_id":
			asset.OrderID = value
		case "vendor":
			asset.Vendor = value
		case "os":
			asset.OS = value
		case "version":
			asset.Version = value
		}
	}
	if strings.TrimSpace(asset.Name) == "" {
		asset.Name = identity
	}
	asset.ProjectID = strings.TrimSpace(asset.Labels["project_id"])
	if asset.ProjectID == "" {
		if value, ok := lookup(scope, "input.project_id"); ok && value != nil {
			asset.ProjectID = strings.TrimSpace(fmt.Sprint(value))
		}
	}
	if asset.ProjectID != "" {
		asset.Labels["project_id"] = asset.ProjectID
	}
	if err := h.store.UpsertAsset(ctx, asset); err != nil {
		return "", err
	}
	return identity, nil
}

func resolveTemplate(template string, scope map[string]any) string {
	return templateRE.ReplaceAllStringFunc(template, func(match string) string {
		path := templateRE.FindStringSubmatch(match)[1]
		value, ok := lookup(scope, path)
		if !ok || value == nil {
			return ""
		}
		return fmt.Sprint(value)
	})
}

func lookup(scope map[string]any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	var current any = scope
	for _, part := range parts {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = object[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}
