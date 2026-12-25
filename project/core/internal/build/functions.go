package build

import (
	"fmt"
	"regexp"
	"strings"
)

var functionIDRE = regexp.MustCompile(`^[a-z][a-z0-9]*(\.[a-z][a-z0-9_]*)+$`)

var functionFieldTypes = map[string]bool{
	"string": true, "number": true, "integer": true, "boolean": true,
	"enum": true, "object": true, "array": true, "any": true,
	"project_id": true, "credential_id": true, "target_id": true,
	"object_id": true, "relation_id": true, "evidence_id": true,
	"baseline_id": true, "execution_id": true, "secret_ref": true,
	"object[]": true, "relation[]": true, "evidence_id[]": true,
	"object_id[]": true, "baseline[]": true, "string[]": true,
}

var coreFunctionHandlers = map[string]bool{
	"system.project.save":      true,
	"system.credential.save":   true,
	"system.credential.test":   true,
	"system.target.add":        true,
	"system.precheck":          true,
	"system.baseline.evaluate": true,
	"system.baseline.confirm":  true,
	"system.baseline.list":     true,
	"system.object.query":      true,
	"system.api.list":          true,
	"system.rule.list":         true,
	"system.event.list":        true,
}

func validateFunctions(plan *Plan) []error {
	var errs []error
	plan.Functions = map[string]string{}
	declaredSubjectTypes := declaredObjectTypes(plan)
	for _, moduleID := range sortedModuleIDs(plan) {
		module := plan.Modules[moduleID]
		for _, function := range module.Provides.Functions {
			prefix := fmt.Sprintf("%s: provides.functions[%s]", module.Path, function.ID)
			if !functionIDRE.MatchString(function.ID) {
				errs = append(errs, fmt.Errorf("%s: invalid function id", prefix))
				continue
			}
			if owner, exists := plan.Functions[function.ID]; exists {
				errs = append(errs, fmt.Errorf("%s: duplicate function id (already declared by %s)", prefix, owner))
				continue
			}
			plan.Functions[function.ID] = moduleID
			if strings.TrimSpace(function.Title) == "" {
				errs = append(errs, fmt.Errorf("%s: title is empty", prefix))
			}
			switch function.SideEffect {
			case "read", "write", "destructive":
			default:
				errs = append(errs, fmt.Errorf("%s: side_effect must be read, write, or destructive", prefix))
			}
			mode := function.Mode
			if mode == "" {
				mode = "async"
			}
			if mode != "sync" && mode != "async" {
				errs = append(errs, fmt.Errorf("%s: mode must be sync or async", prefix))
			}
			switch function.Audience {
			case "tool", "reference", "internal":
			default:
				errs = append(errs, fmt.Errorf("%s: audience must be tool, reference, or internal", prefix))
			}
			if function.SubjectTypes == nil {
				errs = append(errs, fmt.Errorf("%s: subject_types is required; use [] when the function does not target a specific object type", prefix))
			} else {
				errs = append(errs, validateSubjectTypes(prefix+".subject_types", *function.SubjectTypes, declaredSubjectTypes)...)
			}
			switch function.Handler.Type {
			case "capability":
				if len(plan.Capabilities[function.Handler.ID]) == 0 {
					errs = append(errs, fmt.Errorf("%s: handler capability %q is not declared", prefix, function.Handler.ID))
				}
			case "core":
				if !coreFunctionHandlers[function.Handler.ID] {
					errs = append(errs, fmt.Errorf("%s: core handler %q is not registered", prefix, function.Handler.ID))
				}
			default:
				errs = append(errs, fmt.Errorf("%s: handler.type must be capability or core", prefix))
			}
			errs = append(errs, validateFunctionFields(prefix+".inputs", function.Inputs)...)
			errs = append(errs, validateFunctionFields(prefix+".outputs", function.Outputs)...)
		}
	}
	return errs
}

func validateFunctionFields(prefix string, fields []FunctionField) []error {
	var errs []error
	seen := map[string]bool{}
	for _, field := range fields {
		if strings.TrimSpace(field.Name) == "" {
			errs = append(errs, fmt.Errorf("%s: field name is empty", prefix))
			continue
		}
		if seen[field.Name] {
			errs = append(errs, fmt.Errorf("%s: duplicate field %q", prefix, field.Name))
		}
		seen[field.Name] = true
		if !functionFieldTypes[field.Type] {
			errs = append(errs, fmt.Errorf("%s.%s: unknown type %q", prefix, field.Name, field.Type))
		}
		if field.Type == "enum" && len(field.Enum) == 0 {
			errs = append(errs, fmt.Errorf("%s.%s: enum type requires enum values", prefix, field.Name))
		}
	}
	return errs
}
