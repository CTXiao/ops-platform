package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// taxonomyIDRE constrains declared category identifiers. Categories are
// declaration-owned vocabulary, never a frontend table.
var taxonomyIDRE = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type categoryClaim struct {
	title  string
	order  int
	source string
}

type categoryClaims struct {
	byID    map[string]categoryClaim
	byTitle map[string]string
}

func newCategoryClaims() *categoryClaims {
	return &categoryClaims{byID: map[string]categoryClaim{}, byTitle: map[string]string{}}
}

func (c *categoryClaims) add(prefix, id, title string, order int) []error {
	var errs []error
	if id != strings.TrimSpace(id) {
		errs = append(errs, fmt.Errorf("%s: category must not have surrounding whitespace", prefix))
	}
	if title != strings.TrimSpace(title) {
		errs = append(errs, fmt.Errorf("%s: category_title must not have surrounding whitespace", prefix))
	}
	id = strings.TrimSpace(id)
	title = strings.TrimSpace(title)
	if !taxonomyIDRE.MatchString(id) {
		errs = append(errs, fmt.Errorf("%s: category must match [a-z][a-z0-9_]*", prefix))
	}
	if title == "" {
		errs = append(errs, fmt.Errorf("%s: category_title is empty", prefix))
	}
	if order < 1 {
		errs = append(errs, fmt.Errorf("%s: category_order must be >= 1", prefix))
	}
	if len(errs) > 0 {
		return errs
	}
	if existing, ok := c.byID[id]; ok {
		if existing.title != title {
			errs = append(errs, fmt.Errorf("%s: category %q title %q conflicts with %q declared by %s", prefix, id, title, existing.title, existing.source))
		}
		if existing.order != order {
			errs = append(errs, fmt.Errorf("%s: category %q order %d conflicts with %d declared by %s", prefix, id, order, existing.order, existing.source))
		}
		return errs
	}
	if owner, ok := c.byTitle[title]; ok {
		errs = append(errs, fmt.Errorf("%s: category_title %q is already used by category %q", prefix, title, owner))
		return errs
	}
	c.byID[id] = categoryClaim{title: title, order: order, source: prefix}
	c.byTitle[title] = id
	return errs
}

// validateTaxonomy collects every declaration-owned category claim and rejects
// conflicts across object types, functions, and workflows.
func validateTaxonomy(plan *Plan) []error {
	var errs []error
	claims := newCategoryClaims()
	for _, moduleID := range sortedModuleIDs(plan) {
		module := plan.Modules[moduleID]
		for _, objectType := range module.Provides.ObjectTypes {
			prefix := fmt.Sprintf("%s: provides.object_types[%s]", module.Path, objectType.Name)
			errs = append(errs, claims.add(prefix, objectType.Category, objectType.CategoryTitle, objectType.CategoryOrder)...)
		}
		for _, function := range module.Provides.Functions {
			prefix := fmt.Sprintf("%s: provides.functions[%s]", module.Path, function.ID)
			errs = append(errs, claims.add(prefix, function.Category, function.CategoryTitle, function.CategoryOrder)...)
		}
		entry := strings.TrimSpace(module.Entries["workflow"])
		if entry == "" {
			continue
		}
		target := filepath.Join(module.dir, filepath.FromSlash(entry))
		relative, err := filepath.Rel(module.dir, target)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			// validateOrchestrations reports the escaped entry with the workflow prefix.
			continue
		}
		raw, err := os.ReadFile(target)
		if err != nil {
			// validateOrchestrations reports read failures with the workflow prefix.
			continue
		}
		var workflow workflowDoc
		if err := yaml.Unmarshal(raw, &workflow); err != nil {
			// validateOrchestrations reports parse failures with the workflow prefix.
			continue
		}
		prefix := fmt.Sprintf("%s: workflow[%s]", module.Path, workflow.ID)
		errs = append(errs, claims.add(prefix, workflow.Category, workflow.CategoryTitle, workflow.CategoryOrder)...)
	}
	return errs
}

func declaredObjectTypes(plan *Plan) map[string]bool {
	declared := map[string]bool{}
	for _, module := range plan.Modules {
		for _, objectType := range module.Provides.ObjectTypes {
			declared[objectType.Name] = true
		}
	}
	return declared
}

func validateSubjectTypes(prefix string, values []string, declared map[string]bool) []error {
	var errs []error
	seen := map[string]bool{}
	for _, value := range values {
		if value != strings.TrimSpace(value) {
			errs = append(errs, fmt.Errorf("%s: subject type %q must not have surrounding whitespace", prefix, value))
			continue
		}
		name := strings.TrimSpace(value)
		if name == "" {
			errs = append(errs, fmt.Errorf("%s: subject type is empty", prefix))
			continue
		}
		if seen[name] {
			errs = append(errs, fmt.Errorf("%s: duplicate subject type %q", prefix, name))
			continue
		}
		seen[name] = true
		if !objectTypeRE.MatchString(name) {
			errs = append(errs, fmt.Errorf("%s: invalid subject type %q", prefix, name))
			continue
		}
		if !declared[name] {
			errs = append(errs, fmt.Errorf("%s: subject type %q is not declared", prefix, name))
		}
	}
	return errs
}
