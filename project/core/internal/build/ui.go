package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

var uiSlotNames = map[string]bool{
	"object.card":               true,
	"object.list.columns":       true,
	"object.inspector.header":   true,
	"object.inspector.sections": true,
	"object.actions":            true,
	"overview.widgets":          true,
	"execution.detail":          true,
	"project.home.widgets":      true,
	"view.toolbar":              true,
}

type uiManifest struct {
	SchemaVersion string            `yaml:"schema_version"`
	Extends       string            `yaml:"extends"`
	ObjectType    string            `yaml:"object_type"`
	Slots         map[string]any    `yaml:"slots"`
	Components    []uiComponentDecl `yaml:"components"`
}

type uiComponentDecl struct {
	ID   string `yaml:"id"`
	File string `yaml:"file"`
	Slot string `yaml:"slot"`
}

type uiFragment struct {
	module        *Module
	dir           string
	manifest      uiManifest
	ownComponents []UIComponent
}

// loadUIFragments reads frontend/ui.yaml for every module, validates it, and
// resolves parent/child overlays into plan.UIFragments. Legacy frontend/index.md
// files are ignored until a module adopts ui.yaml; both together are rejected.
func loadUIFragments(plan *Plan) []error {
	raws := map[string]*uiFragment{}
	var errs []error
	for _, id := range sortedModuleIDs(plan) {
		module := plan.Modules[id]
		path := filepath.Join(module.dir, "frontend", "ui.yaml")
		raw, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			errs = append(errs, fmt.Errorf("%s: read frontend/ui.yaml: %w", module.Path, err))
			continue
		}
		if _, statErr := os.Stat(filepath.Join(module.dir, "frontend", "index.md")); statErr == nil {
			errs = append(errs, fmt.Errorf("%s: frontend/index.md is retired; remove it when using frontend/ui.yaml", module.Path))
			continue
		}
		if entry := strings.TrimSpace(module.Entries["frontend"]); entry != "" && entry != "frontend/ui.yaml" {
			errs = append(errs, fmt.Errorf("%s: entries.frontend must point to frontend/ui.yaml when ui.yaml exists", module.Path))
			continue
		}
		var manifest uiManifest
		decoder := yaml.NewDecoder(bytes.NewReader(raw))
		decoder.KnownFields(true)
		if err := decoder.Decode(&manifest); err != nil {
			errs = append(errs, fmt.Errorf("%s: frontend/ui.yaml: %w", module.Path, err))
			continue
		}
		if manifest.SchemaVersion != "1.0" {
			errs = append(errs, fmt.Errorf("%s: frontend/ui.yaml schema_version must be 1.0", module.Path))
			continue
		}
		if len(manifest.Slots) == 0 && len(manifest.Components) == 0 {
			errs = append(errs, fmt.Errorf("%s: frontend/ui.yaml must declare slots or components", module.Path))
			continue
		}
		for slot, value := range manifest.Slots {
			manifest.Slots[slot] = normalizeYAML(value)
		}
		fragment := &uiFragment{module: module, dir: filepath.Join(module.dir, "frontend"), manifest: manifest}
		if err := validateUIFragment(fragment, plan); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", module.Path, err))
			continue
		}
		raws[id] = fragment
	}
	if len(errs) > 0 {
		return errs
	}

	resolved := map[string]*UIFragment{}
	var resolve func(string) (*UIFragment, error)
	resolve = func(id string) (*UIFragment, error) {
		if out, ok := resolved[id]; ok {
			return out, nil
		}
		fragment, ok := raws[id]
		if !ok {
			return nil, nil
		}
		slots := cloneMap(fragment.manifest.Slots)
		components := append([]UIComponent(nil), fragment.ownComponents...)
		extends := ""
		objectType := fragment.manifest.ObjectType
		if fragment.manifest.Extends != "" {
			parent, ok := plan.Modules[fragment.manifest.Extends]
			if !ok {
				return nil, fmt.Errorf("extends unknown module %q", fragment.manifest.Extends)
			}
			parentFragment, err := resolve(parent.ID)
			if err != nil {
				return nil, err
			}
			if parentFragment == nil {
				return nil, fmt.Errorf("extends %q but parent has no frontend/ui.yaml", parent.ID)
			}
			slots, err = mergeUISlots(parentFragment.Slots, slots)
			if err != nil {
				return nil, err
			}
			components = append(append([]UIComponent(nil), parentFragment.Components...), components...)
			extends = parent.ID
			if objectType == "" {
				objectType = parentFragment.ObjectType
			}
		}
		seen := map[string]bool{}
		deduped := make([]UIComponent, 0, len(components))
		for _, component := range components {
			if seen[component.ID] {
				return nil, fmt.Errorf("duplicate fragment component %q", component.ID)
			}
			seen[component.ID] = true
			deduped = append(deduped, component)
		}
		out := &UIFragment{
			Module:     id,
			Extends:    extends,
			ObjectType: objectType,
			Slots:      slots,
			Components: deduped,
		}
		resolved[id] = out
		return out, nil
	}
	for _, id := range sortedModuleIDs(plan) {
		if _, ok := raws[id]; !ok {
			continue
		}
		if _, err := resolve(id); err != nil {
			errs = append(errs, fmt.Errorf("%s: frontend/ui.yaml: %w", plan.Modules[id].Path, err))
		}
	}
	if len(errs) > 0 {
		return errs
	}
	plan.UIFragments = resolved
	return nil
}

func validateUIFragment(fragment *uiFragment, plan *Plan) error {
	module := fragment.module
	if fragment.manifest.Extends != "" {
		parent, ok := plan.Modules[fragment.manifest.Extends]
		if !ok {
			return fmt.Errorf("extends unknown module %q", fragment.manifest.Extends)
		}
		if module.Parent == nil || *module.Parent != parent.ID {
			return fmt.Errorf("extends %q must be the direct parent %q", fragment.manifest.Extends, parent.ID)
		}
	}
	if fragment.manifest.ObjectType != "" && !moduleDeclaresObjectType(module, fragment.manifest.ObjectType) {
		return fmt.Errorf("object_type %q is not declared by module %s", fragment.manifest.ObjectType, module.ID)
	}
	isChild := fragment.manifest.Extends != ""
	for slot, value := range fragment.manifest.Slots {
		if !uiSlotNames[slot] {
			return fmt.Errorf("unknown slot %q", slot)
		}
		if err := validateUISlot(slot, value, isChild, plan); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	for _, decl := range fragment.manifest.Components {
		if decl.ID == "" || decl.File == "" || decl.Slot == "" {
			return fmt.Errorf("components must declare id, file, slot")
		}
		if !strings.HasPrefix(decl.ID, module.ID+".") {
			return fmt.Errorf("component id %q must start with %q", decl.ID, module.ID+".")
		}
		if seen[decl.ID] {
			return fmt.Errorf("duplicate component id %q", decl.ID)
		}
		seen[decl.ID] = true
		if !uiSlotNames[decl.Slot] {
			return fmt.Errorf("component %q uses unknown slot %q", decl.ID, decl.Slot)
		}
		clean := filepath.Clean(filepath.FromSlash(decl.File))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return fmt.Errorf("component %q escapes module frontend directory", decl.ID)
		}
		target := filepath.Join(fragment.dir, clean)
		relative, err := filepath.Rel(fragment.dir, target)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("component %q escapes module frontend directory", decl.ID)
		}
		if _, err := os.Stat(target); err != nil {
			return fmt.Errorf("component %q file %q: %w", decl.ID, decl.File, err)
		}
		fragment.ownComponents = append(fragment.ownComponents, UIComponent{
			Module: module.ID,
			ID:     decl.ID,
			File:   decl.File,
			Slot:   decl.Slot,
		})
	}
	return nil
}

func moduleDeclaresObjectType(module *Module, name string) bool {
	for _, objectType := range module.Provides.ObjectTypes {
		if objectType.Name == name {
			return true
		}
	}
	for _, objectType := range module.Compatibility.ObjectTypes {
		if objectType == name {
			return true
		}
	}
	return false
}

func validateUISlot(slot string, value any, isChild bool, plan *Plan) error {
	switch slot {
	case "object.card", "object.inspector.header":
		fields, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("slot %q must be a mapping", slot)
		}
		for key := range fields {
			switch key {
			case "visual", "fields", "add_fields":
			default:
				return fmt.Errorf("slot %q has unknown key %q", slot, key)
			}
		}
		if isChild {
			if _, ok := fields["fields"]; ok {
				return fmt.Errorf("child slot %q must use add_fields, not fields", slot)
			}
		}
		for _, key := range []string{"fields", "add_fields"} {
			if raw, ok := fields[key]; ok {
				if _, err := uiStrings(raw); err != nil {
					return fmt.Errorf("slot %q %s: %w", slot, key, err)
				}
			}
		}
	case "object.list.columns":
		columns, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("slot %q must be a mapping", slot)
		}
		for key := range columns {
			switch key {
			case "columns", "add_columns":
			default:
				return fmt.Errorf("slot %q has unknown key %q", slot, key)
			}
		}
		if isChild {
			if _, ok := columns["columns"]; ok {
				return fmt.Errorf("child slot %q must use add_columns, not columns", slot)
			}
		}
		for _, key := range []string{"columns", "add_columns"} {
			if raw, ok := columns[key]; ok {
				if _, err := uiStrings(raw); err != nil {
					return fmt.Errorf("slot %q %s: %w", slot, key, err)
				}
			}
		}
	case "object.inspector.sections":
		list, ok := value.([]any)
		if !ok {
			return fmt.Errorf("slot %q must be a sequence", slot)
		}
		seen := map[string]bool{}
		for _, item := range list {
			section, ok := item.(map[string]any)
			if !ok {
				return fmt.Errorf("slot %q items must be mappings", slot)
			}
			id, _ := section["id"].(string)
			if id == "" {
				return fmt.Errorf("slot %q item is missing id", slot)
			}
			if seen[id] {
				return fmt.Errorf("slot %q has duplicate id %q", slot, id)
			}
			seen[id] = true
			if raw, ok := section["fields"]; ok {
				if _, err := uiStrings(raw); err != nil {
					return fmt.Errorf("section %q fields: %w", id, err)
				}
			}
		}
	case "object.actions":
		list, ok := value.([]any)
		if !ok {
			return fmt.Errorf("slot %q must be a sequence", slot)
		}
		seen := map[string]bool{}
		for _, item := range list {
			action, ok := item.(map[string]any)
			if !ok {
				return fmt.Errorf("slot %q items must be mappings", slot)
			}
			id, _ := action["id"].(string)
			if id == "" {
				return fmt.Errorf("slot %q item is missing id", slot)
			}
			if seen[id] {
				return fmt.Errorf("slot %q has duplicate id %q", slot, id)
			}
			seen[id] = true
			capability, _ := action["capability"].(string)
			if capability == "" {
				return fmt.Errorf("action %q must declare capability", id)
			}
			if _, ok := plan.Capabilities[capability]; !ok {
				return fmt.Errorf("action %q capability %q is not declared", id, capability)
			}
			confirm, _ := action["confirm"].(bool)
			destructive, _ := action["destructive"].(bool)
			if destructive && !confirm {
				return fmt.Errorf("action %q is destructive and must set confirm: true", id)
			}
		}
	default:
		switch value.(type) {
		case map[string]any, []any:
		default:
			return fmt.Errorf("slot %q must be a mapping or sequence", slot)
		}
	}
	return nil
}

func mergeUISlots(parent, child map[string]any) (map[string]any, error) {
	out := cloneMap(parent)
	for slot, childValue := range child {
		parentValue, ok := out[slot]
		if !ok {
			out[slot] = normalizeUISlot(childValue)
			continue
		}
		merged, err := mergeUISlot(slot, parentValue, childValue)
		if err != nil {
			return nil, fmt.Errorf("slot %q: %w", slot, err)
		}
		out[slot] = merged
	}
	return out, nil
}

func mergeUISlot(slot string, parentValue, childValue any) (any, error) {
	switch parent := parentValue.(type) {
	case map[string]any:
		child, ok := childValue.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("parent is a mapping, child is not")
		}
		return mergeUIMap(slot, parent, child)
	case []any:
		child, ok := childValue.([]any)
		if !ok {
			return nil, fmt.Errorf("parent is a sequence, child is not")
		}
		return mergeUIList(slot, parent, child)
	default:
		return nil, fmt.Errorf("unsupported slot value type %T", parentValue)
	}
}

func mergeUIMap(slot string, parent, child map[string]any) (map[string]any, error) {
	out := cloneMap(parent)
	for key, value := range child {
		switch key {
		case "fields", "columns":
			if _, exists := out[key]; exists {
				return nil, fmt.Errorf("child must use add_%s, not %s", key, key)
			}
			out[key] = normalizeYAML(value)
		case "add_fields":
			items, err := uiStrings(value)
			if err != nil {
				return nil, err
			}
			existing, _ := uiStrings(out["fields"])
			out["fields"] = append(existing, items...)
		case "add_columns":
			items, err := uiStrings(value)
			if err != nil {
				return nil, err
			}
			existing, _ := uiStrings(out["columns"])
			out["columns"] = append(existing, items...)
		default:
			out[key] = normalizeYAML(value)
		}
	}
	delete(out, "add_fields")
	delete(out, "add_columns")
	return out, nil
}

func mergeUIList(slot string, parent, child []any) ([]any, error) {
	out := append([]any{}, parent...)
	ids := map[string]bool{}
	parentByCapability := map[string]map[string]any{}
	for _, item := range out {
		if mapping, ok := item.(map[string]any); ok {
			if id, _ := mapping["id"].(string); id != "" {
				ids[id] = true
			}
			if capability, _ := mapping["capability"].(string); capability != "" {
				parentByCapability[capability] = mapping
			}
		}
	}
	for _, item := range child {
		mapping, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("sequence items must be mappings")
		}
		id, _ := mapping["id"].(string)
		if id == "" {
			return nil, fmt.Errorf("sequence item is missing id")
		}
		if ids[id] {
			return nil, fmt.Errorf("duplicate id %q", id)
		}
		if slot == "object.actions" {
			capability, _ := mapping["capability"].(string)
			if parentAction, ok := parentByCapability[capability]; ok {
				if boolValue(parentAction["confirm"]) && !boolValue(mapping["confirm"]) {
					return nil, fmt.Errorf("action %q cannot weaken confirm for capability %q", id, capability)
				}
				if boolValue(parentAction["destructive"]) && !boolValue(mapping["destructive"]) {
					return nil, fmt.Errorf("action %q cannot weaken destructive for capability %q", id, capability)
				}
			}
		}
		ids[id] = true
		out = append(out, normalizeYAML(item))
	}
	return out, nil
}

func boolValue(value any) bool {
	boolean, _ := value.(bool)
	return boolean
}

func normalizeUISlot(value any) any {
	mapping, ok := value.(map[string]any)
	if !ok {
		return value
	}
	out := cloneMap(mapping)
	if raw, ok := out["add_fields"]; ok {
		items, _ := uiStrings(raw)
		existing, _ := uiStrings(out["fields"])
		out["fields"] = append(existing, items...)
		delete(out, "add_fields")
	}
	if raw, ok := out["add_columns"]; ok {
		items, _ := uiStrings(raw)
		existing, _ := uiStrings(out["columns"])
		out["columns"] = append(existing, items...)
		delete(out, "add_columns")
	}
	return out
}

func normalizeYAML(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[key] = normalizeYAML(item)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[fmt.Sprint(key)] = normalizeYAML(item)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for index, item := range typed {
			out[index] = normalizeYAML(item)
		}
		return out
	default:
		return value
	}
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = normalizeYAML(value)
	}
	return out
}

func uiStrings(value any) ([]string, error) {
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case []string:
		return typed, nil
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			text, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("must be an array of strings")
			}
			out = append(out, text)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("must be an array of strings")
	}
}
