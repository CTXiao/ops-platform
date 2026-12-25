package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type workflowDoc struct {
	SchemaVersion string          `yaml:"schema_version"`
	ID            string          `yaml:"id"`
	Title         string          `yaml:"title"`
	Description   string          `yaml:"description"`
	Category      string          `yaml:"category"`
	CategoryTitle string          `yaml:"category_title"`
	CategoryOrder int             `yaml:"category_order"`
	SubjectTypes  *[]string       `yaml:"subject_types"`
	ActionScope   string          `yaml:"action_scope"`
	Inputs        []workflowInput `yaml:"inputs"`
	Steps         []workflowStep  `yaml:"steps"`
}

type workflowInput struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Required bool   `yaml:"required"`
}

type workflowStep struct {
	ID          string            `yaml:"id"`
	Title       string            `yaml:"title"`
	Capability  string            `yaml:"capability"`
	Function    string            `yaml:"function"`
	Group       string            `yaml:"group"`
	Mode        string            `yaml:"mode"`
	DependsOn   []string          `yaml:"depends_on"`
	Confirm     bool              `yaml:"confirm"`
	Destructive bool              `yaml:"destructive"`
	Inputs      map[string]string `yaml:"inputs"`
	Outputs     []string          `yaml:"outputs"`
}

var workflowRefRE = regexp.MustCompile(`\$\{(inputs|steps)\.([A-Za-z0-9_]+)(?:\.outputs\.([A-Za-z0-9_]+))?\}`)

func validateOrchestrations(plan *Plan) []error {
	var errs []error
	declaredSubjectTypes := declaredObjectTypes(plan)
	for _, moduleID := range sortedModuleIDs(plan) {
		module := plan.Modules[moduleID]
		entry := strings.TrimSpace(module.Entries["workflow"])
		if entry == "" {
			continue
		}
		prefix := fmt.Sprintf("%s: workflow", module.Path)
		target := filepath.Join(module.dir, filepath.FromSlash(entry))
		relative, err := filepath.Rel(module.dir, target)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			errs = append(errs, fmt.Errorf("%s: entry escapes module directory", prefix))
			continue
		}
		raw, err := os.ReadFile(target)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: read: %w", prefix, err))
			continue
		}
		var workflow workflowDoc
		if err := yaml.Unmarshal(raw, &workflow); err != nil {
			errs = append(errs, fmt.Errorf("%s: parse: %w", prefix, err))
			continue
		}
		if workflow.SchemaVersion != "1.0" {
			errs = append(errs, fmt.Errorf("%s: schema_version must be 1.0", prefix))
		}
		if workflow.ID != module.ID {
			errs = append(errs, fmt.Errorf("%s: id %q must equal module id %q", prefix, workflow.ID, module.ID))
		}
		if strings.TrimSpace(workflow.Title) == "" {
			errs = append(errs, fmt.Errorf("%s: title is empty", prefix))
		}
		if workflow.ActionScope != "onboarding" && workflow.ActionScope != "project" {
			errs = append(errs, fmt.Errorf("%s: action_scope must be onboarding or project", prefix))
		}
		if workflow.SubjectTypes == nil {
			errs = append(errs, fmt.Errorf("%s: subject_types is required; use [] when the workflow does not target a specific object type", prefix))
		} else {
			errs = append(errs, validateSubjectTypes(prefix+".subject_types", *workflow.SubjectTypes, declaredSubjectTypes)...)
		}
		inputNames := map[string]bool{}
		for _, input := range workflow.Inputs {
			if strings.TrimSpace(input.Name) == "" {
				errs = append(errs, fmt.Errorf("%s: input name is empty", prefix))
				continue
			}
			if inputNames[input.Name] {
				errs = append(errs, fmt.Errorf("%s: duplicate input %q", prefix, input.Name))
			}
			inputNames[input.Name] = true
		}
		if len(workflow.Steps) == 0 {
			errs = append(errs, fmt.Errorf("%s: no steps", prefix))
			continue
		}
		stepByID := map[string]workflowStep{}
		for _, step := range workflow.Steps {
			if strings.TrimSpace(step.ID) == "" {
				errs = append(errs, fmt.Errorf("%s: step with empty id", prefix))
				continue
			}
			if _, exists := stepByID[step.ID]; exists {
				errs = append(errs, fmt.Errorf("%s: duplicate step id %q", prefix, step.ID))
				continue
			}
			if strings.TrimSpace(step.Title) == "" {
				errs = append(errs, fmt.Errorf("%s: step %q title is empty", prefix, step.ID))
			}
			if step.Capability == "" && step.Function == "" {
				errs = append(errs, fmt.Errorf("%s: step %q must declare capability or function", prefix, step.ID))
			}
			if step.Capability != "" && len(plan.Capabilities[step.Capability]) == 0 {
				errs = append(errs, fmt.Errorf("%s: step %q capability %q is not declared", prefix, step.ID, step.Capability))
			}
			if step.Function != "" {
				if _, ok := plan.Functions[step.Function]; !ok {
					errs = append(errs, fmt.Errorf("%s: step %q function %q is not declared", prefix, step.ID, step.Function))
				}
				if function := functionByID(plan, step.Function); function != nil {
					if function.SideEffect == "destructive" && !step.Confirm {
						errs = append(errs, fmt.Errorf("%s: step %q calls destructive function %q and must set confirm: true", prefix, step.ID, step.Function))
					}
					for name := range step.Inputs {
						if !functionHasInput(function, name) {
							errs = append(errs, fmt.Errorf("%s: step %q maps unknown input %q for function %q", prefix, step.ID, name, step.Function))
						}
					}
				}
			}
			if step.Destructive && !step.Confirm {
				errs = append(errs, fmt.Errorf("%s: step %q is destructive and must set confirm: true", prefix, step.ID))
			}
			stepByID[step.ID] = step
		}
		for _, step := range workflow.Steps {
			for _, dependency := range step.DependsOn {
				if _, ok := stepByID[dependency]; !ok {
					errs = append(errs, fmt.Errorf("%s: step %q depends on unknown step %q", prefix, step.ID, dependency))
				}
			}
			for key, ref := range step.Inputs {
				matches := workflowRefRE.FindAllStringSubmatch(ref, -1)
				if len(matches) == 0 && strings.Contains(ref, "${") {
					errs = append(errs, fmt.Errorf("%s: step %q input %q has invalid reference %q", prefix, step.ID, key, ref))
					continue
				}
				for _, match := range matches {
					if match[1] == "inputs" {
						if !inputNames[match[2]] {
							errs = append(errs, fmt.Errorf("%s: step %q input %q references unknown workflow input %q", prefix, step.ID, key, match[2]))
						}
						continue
					}
					source, ok := stepByID[match[2]]
					if !ok {
						errs = append(errs, fmt.Errorf("%s: step %q input %q references unknown step %q", prefix, step.ID, key, match[2]))
						continue
					}
					outputName := match[3]
					if outputName == "" {
						errs = append(errs, fmt.Errorf("%s: step %q input %q references step %q without outputs.<name>", prefix, step.ID, key, match[2]))
						continue
					}
					if !stepHasOutput(plan, source, outputName) {
						errs = append(errs, fmt.Errorf("%s: step %q input %q references unknown output %q of step %q", prefix, step.ID, key, outputName, match[2]))
					}
				}
			}
		}
		if cycle := workflowCycle(workflow.Steps); cycle != "" {
			errs = append(errs, fmt.Errorf("%s: dependency cycle: %s", prefix, cycle))
		}
	}
	return errs
}

func functionByID(plan *Plan, id string) *FunctionDecl {
	owner, ok := plan.Functions[id]
	if !ok {
		return nil
	}
	module := plan.Modules[owner]
	if module == nil {
		return nil
	}
	for index := range module.Provides.Functions {
		if module.Provides.Functions[index].ID == id {
			return &module.Provides.Functions[index]
		}
	}
	return nil
}

func functionHasInput(function *FunctionDecl, name string) bool {
	for _, field := range function.Inputs {
		if field.Name == name {
			return true
		}
	}
	return false
}

func stepHasOutput(plan *Plan, step workflowStep, name string) bool {
	if len(step.Outputs) > 0 {
		for _, output := range step.Outputs {
			if output == name {
				return true
			}
		}
		return false
	}
	if step.Function != "" {
		if function := functionByID(plan, step.Function); function != nil {
			for _, output := range function.Outputs {
				if output.Name == name {
					return true
				}
			}
		}
	}
	return false
}

func workflowCycle(steps []workflowStep) string {
	indegree := map[string]int{}
	edges := map[string][]string{}
	for _, step := range steps {
		indegree[step.ID] = 0
	}
	for _, step := range steps {
		for _, dependency := range step.DependsOn {
			if _, ok := indegree[dependency]; !ok {
				continue
			}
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
	if processed != len(indegree) {
		return "workflow dependency cycle"
	}
	return ""
}
