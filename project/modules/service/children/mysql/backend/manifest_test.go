package backend

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMySQLManifestDeclaresReadOnlyTopologyContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "module.json"))
	if err != nil {
		t.Fatalf("read module.json: %v", err)
	}
	var manifest struct {
		Provides struct {
			Capabilities []string `json:"capabilities"`
			Functions    []struct {
				ID            string                        `json:"id"`
				Handler       struct{ Type, ID string }     `json:"handler"`
				Category      string                        `json:"category"`
				CategoryTitle string                        `json:"category_title"`
				CategoryOrder int                           `json:"category_order"`
				SubjectTypes  []string                      `json:"subject_types"`
				Audience      string                        `json:"audience"`
				SideEffect    string                        `json:"side_effect"`
				Mode          string                        `json:"mode"`
				Inputs        []struct{ Name, Type string } `json:"inputs"`
				Outputs       []struct{ Name, Type string } `json:"outputs"`
			} `json:"functions"`
		} `json:"provides"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("decode module.json: %v", err)
	}
	capabilities := map[string]bool{}
	for _, capability := range manifest.Provides.Capabilities {
		capabilities[capability] = true
	}
	for _, want := range []string{CapabilityInventory, CapabilityTopology} {
		if !capabilities[want] {
			t.Fatalf("manifest lacks capability %q", want)
		}
	}
	foundInventory, foundTopology := false, false
	for _, function := range manifest.Provides.Functions {
		switch function.ID {
		case "service.mysql.collect":
			foundInventory = true
			if function.Handler.Type != "capability" || function.Handler.ID != CapabilityInventory {
				t.Fatalf("inventory function handler changed: %+v", function.Handler)
			}
		case FunctionCollectTopology:
			foundTopology = true
			if function.Handler.Type != "capability" || function.Handler.ID != CapabilityTopology {
				t.Fatalf("topology handler = %+v", function.Handler)
			}
			if function.Category != "collection" || function.CategoryTitle != "采集" || function.CategoryOrder != 20 {
				t.Fatalf("topology category = %s/%s/%d", function.Category, function.CategoryTitle, function.CategoryOrder)
			}
			if len(function.SubjectTypes) != 1 || function.SubjectTypes[0] != "mysql" {
				t.Fatalf("topology subject_types = %v", function.SubjectTypes)
			}
			if function.Audience != "tool" || function.SideEffect != "read" || function.Mode != "async" {
				t.Fatalf("topology audience/side_effect/mode = %s/%s/%s", function.Audience, function.SideEffect, function.Mode)
			}
			inputs := map[string]bool{}
			for _, input := range function.Inputs {
				inputs[input.Name] = true
			}
			for _, want := range []string{"project_id", "host", "port", "user", "credential_id", "snapshot", "instances"} {
				if !inputs[want] {
					t.Fatalf("topology function lacks input %q", want)
				}
			}
			outputs := map[string]bool{}
			for _, output := range function.Outputs {
				outputs[output.Name] = true
			}
			for _, want := range []string{"objects", "relations", "evidence", "capabilities"} {
				if !outputs[want] {
					t.Fatalf("topology function lacks output %q", want)
				}
			}
		}
	}
	if !foundInventory {
		t.Fatalf("manifest lost service.mysql.collect inventory function")
	}
	if !foundTopology {
		t.Fatalf("manifest lacks %s function", FunctionCollectTopology)
	}
}
