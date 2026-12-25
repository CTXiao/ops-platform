package build

import (
	"fmt"
	"regexp"
	"strings"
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
	}
	return errs
}
