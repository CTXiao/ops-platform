package build

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var objectTypeRE = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var matchSignalRE = regexp.MustCompile(`^[a-z][a-z0-9_.-]*$`)

var cardinalities = map[string]bool{
	"one_to_one":   true,
	"one_to_many":  true,
	"many_to_one":  true,
	"many_to_many": true,
}

// validateModuleRegistry checks declarations that are local to one module.
func validateModuleRegistry(module *Module) error {
	seen := map[string]bool{}
	for _, objectType := range module.Provides.ObjectTypes {
		if !objectTypeRE.MatchString(objectType.Name) {
			return fmt.Errorf("%s: object type %q must match [a-z][a-z0-9_]*", module.Path, objectType.Name)
		}
		if strings.TrimSpace(objectType.DisplayName) == "" {
			return fmt.Errorf("%s: object type %q display_name is empty", module.Path, objectType.Name)
		}
		if strings.TrimSpace(objectType.Identity) == "" {
			return fmt.Errorf("%s: object type %q identity is empty", module.Path, objectType.Name)
		}
		if seen[objectType.Name] {
			return fmt.Errorf("%s: object type %q is declared twice", module.Path, objectType.Name)
		}
		if objectType.Match != nil {
			if len(objectType.Match.Signals) == 0 {
				return fmt.Errorf("%s: object type %q match.signals must not be empty", module.Path, objectType.Name)
			}
			seenSignals := map[string]bool{}
			for _, signal := range objectType.Match.Signals {
				if !matchSignalRE.MatchString(signal) {
					return fmt.Errorf("%s: object type %q has invalid match signal %q", module.Path, objectType.Name, signal)
				}
				if seenSignals[signal] {
					return fmt.Errorf("%s: object type %q repeats match signal %q", module.Path, objectType.Name, signal)
				}
				seenSignals[signal] = true
			}
		}
		seen[objectType.Name] = true
	}
	for _, relation := range module.Relations {
		if !objectTypeRE.MatchString(relation.SourceType) || !objectTypeRE.MatchString(relation.TargetType) {
			return fmt.Errorf("%s: relation %q->%q must use declared object type names", module.Path, relation.SourceType, relation.TargetType)
		}
		if strings.TrimSpace(relation.Semantics) == "" {
			return fmt.Errorf("%s: relation %q->%q has empty semantics", module.Path, relation.SourceType, relation.TargetType)
		}
		if !cardinalities[relation.Cardinality] {
			return fmt.Errorf("%s: relation %q has invalid cardinality %q", module.Path, relation.Semantics, relation.Cardinality)
		}
		if relation.Discovery != nil {
			if strings.TrimSpace(relation.Discovery.Scenario) == "" {
				return fmt.Errorf("%s: relation %q has empty discovery scenario", module.Path, relation.Semantics)
			}
			if relation.Discovery.Order < 1 {
				return fmt.Errorf("%s: relation %q discovery order must be >= 1", module.Path, relation.Semantics)
			}
			if strings.TrimSpace(relation.Discovery.Capability) == "" {
				return fmt.Errorf("%s: relation %q discovery needs a capability", module.Path, relation.Semantics)
			}
		}
	}
	return nil
}

// validateRegistry checks cross-module uniqueness and references.
func validateRegistry(plan *Plan) []error {
	var errs []error
	ids := make([]string, 0, len(plan.Modules))
	for id := range plan.Modules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	owners := map[string]string{}
	for _, id := range ids {
		for _, objectType := range plan.Modules[id].Provides.ObjectTypes {
			if previous, exists := owners[objectType.Name]; exists {
				errs = append(errs, fmt.Errorf("object type %q is declared by both %s and %s", objectType.Name, previous, id))
				continue
			}
			owners[objectType.Name] = id
		}
	}
	edges := map[string]string{}
	scenarioOrders := map[string]map[int]bool{}
	for _, id := range ids {
		module := plan.Modules[id]
		for _, relation := range module.Relations {
			if _, exists := owners[relation.SourceType]; !exists {
				errs = append(errs, fmt.Errorf("%s: relation source type %q is not declared by any module", module.Path, relation.SourceType))
			}
			if _, exists := owners[relation.TargetType]; !exists {
				errs = append(errs, fmt.Errorf("%s: relation target type %q is not declared by any module", module.Path, relation.TargetType))
			}
			key := relation.SourceType + "|" + relation.TargetType + "|" + relation.Semantics
			if previous, exists := edges[key]; exists {
				errs = append(errs, fmt.Errorf("%s: relation %s is already declared by %s", module.Path, key, previous))
			} else {
				edges[key] = module.ID
			}
			if relation.Discovery != nil {
				scene := relation.Discovery.Scenario
				if scenarioOrders[scene] == nil {
					scenarioOrders[scene] = map[int]bool{}
				}
				if scenarioOrders[scene][relation.Discovery.Order] {
					errs = append(errs, fmt.Errorf("%s: scenario %q reuses discovery order %d", module.Path, scene, relation.Discovery.Order))
				}
				scenarioOrders[scene][relation.Discovery.Order] = true
				if _, exists := plan.Capabilities[relation.Discovery.Capability]; !exists {
					errs = append(errs, fmt.Errorf("%s: discovery capability %q is not provided by any module", module.Path, relation.Discovery.Capability))
				}
			}
		}
	}
	for scene, orders := range scenarioOrders {
		numbers := make([]int, 0, len(orders))
		for order := range orders {
			numbers = append(numbers, order)
		}
		sort.Ints(numbers)
		for index, number := range numbers {
			if number != index+1 {
				errs = append(errs, fmt.Errorf("scenario %q discovery order must start at 1 and be contiguous", scene))
				break
			}
		}
	}
	return errs
}
