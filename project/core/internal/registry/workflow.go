package registry

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Workflow is the parsed orchestration definition referenced by an
// orchestration package's entries.workflow.
type Workflow struct {
	SchemaVersion string           `json:"schema_version" yaml:"schema_version"`
	ID            string           `json:"id" yaml:"id"`
	Title         string           `json:"title" yaml:"title"`
	Description   string           `json:"description,omitempty" yaml:"description"`
	Category      string           `json:"category" yaml:"category"`
	CategoryTitle string           `json:"category_title" yaml:"category_title"`
	CategoryOrder int              `json:"category_order" yaml:"category_order"`
	SubjectTypes  []string         `json:"subject_types" yaml:"subject_types"`
	ActionScope   string           `json:"action_scope" yaml:"action_scope"`
	Inputs        []WorkflowInput  `json:"inputs" yaml:"inputs"`
	Steps         []WorkflowStep   `json:"steps" yaml:"steps"`
	Outputs       []map[string]any `json:"outputs,omitempty" yaml:"outputs"`
}

type WorkflowInput struct {
	Name     string `json:"name" yaml:"name"`
	Type     string `json:"type" yaml:"type"`
	Required bool   `json:"required" yaml:"required"`
}

type WorkflowStep struct {
	ID          string            `json:"id" yaml:"id"`
	Title       string            `json:"title" yaml:"title"`
	Capability  string            `json:"capability,omitempty" yaml:"capability"`
	Function    string            `json:"function,omitempty" yaml:"function"`
	Group       string            `json:"group,omitempty" yaml:"group"`
	Mode        string            `json:"mode,omitempty" yaml:"mode"`
	DependsOn   []string          `json:"depends_on,omitempty" yaml:"depends_on"`
	Confirm     bool              `json:"confirm" yaml:"confirm"`
	Destructive bool              `json:"destructive" yaml:"destructive"`
	Outputs     []string          `json:"outputs,omitempty" yaml:"outputs"`
	Inputs      map[string]string `json:"inputs,omitempty" yaml:"inputs"`
}

func loadWorkflow(dir, entry, moduleID string) (*Workflow, error) {
	clean := filepath.Clean(filepath.FromSlash(entry))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("workflow entry escapes module directory: %q", entry)
	}
	target := filepath.Join(dir, clean)
	relative, err := filepath.Rel(dir, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("workflow entry escapes module directory: %q", entry)
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		return nil, fmt.Errorf("read workflow %q: %w", entry, err)
	}
	var workflow Workflow
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(&workflow); err != nil {
		return nil, fmt.Errorf("workflow %q: %w", entry, err)
	}
	if workflow.SchemaVersion != "1.0" {
		return nil, fmt.Errorf("workflow %q schema_version must be 1.0", entry)
	}
	if workflow.ID != moduleID {
		return nil, fmt.Errorf("workflow id %q must equal module id %q", workflow.ID, moduleID)
	}
	if strings.TrimSpace(workflow.Title) == "" {
		return nil, fmt.Errorf("workflow %q title is empty", entry)
	}
	if len(workflow.Steps) == 0 {
		return nil, fmt.Errorf("workflow %q has no steps", entry)
	}
	seen := map[string]bool{}
	for _, step := range workflow.Steps {
		if strings.TrimSpace(step.ID) == "" {
			return nil, fmt.Errorf("workflow %q has a step with empty id", entry)
		}
		if seen[step.ID] {
			return nil, fmt.Errorf("workflow %q has duplicate step id %q", entry, step.ID)
		}
		seen[step.ID] = true
		if strings.TrimSpace(step.Capability) == "" && strings.TrimSpace(step.Function) == "" {
			return nil, fmt.Errorf("workflow %q step %q must declare capability or function", entry, step.ID)
		}
		if step.Destructive && !step.Confirm {
			return nil, fmt.Errorf("workflow %q step %q is destructive and must set confirm: true", entry, step.ID)
		}
	}
	for _, step := range workflow.Steps {
		for _, dependency := range step.DependsOn {
			if !seen[dependency] {
				return nil, fmt.Errorf("workflow %q step %q depends on unknown step %q", entry, step.ID, dependency)
			}
		}
	}
	indegree := map[string]int{}
	edges := map[string][]string{}
	for _, step := range workflow.Steps {
		indegree[step.ID] = 0
	}
	for _, step := range workflow.Steps {
		for _, dependency := range step.DependsOn {
			edges[dependency] = append(edges[dependency], step.ID)
			indegree[step.ID]++
		}
	}
	ready := make([]string, 0, len(indegree))
	for id, degree := range indegree {
		if degree == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	processed := 0
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		processed++
		for _, next := range edges[id] {
			indegree[next]--
			if indegree[next] == 0 {
				ready = append(ready, next)
			}
		}
	}
	if processed != len(workflow.Steps) {
		return nil, fmt.Errorf("workflow %q has a dependency cycle", entry)
	}
	return &workflow, nil
}
