package backend

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type lbManifestFunction struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Handler struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	} `json:"handler"`
	Category      string   `json:"category"`
	CategoryTitle string   `json:"category_title"`
	CategoryOrder int      `json:"category_order"`
	SubjectTypes  []string `json:"subject_types"`
	Audience      string   `json:"audience"`
	SideEffect    string   `json:"side_effect"`
	Mode          string   `json:"mode"`
}

type lbManifestObjectType struct {
	Name          string `json:"name"`
	DisplayName   string `json:"display_name"`
	Identity      string `json:"identity"`
	Category      string `json:"category"`
	CategoryTitle string `json:"category_title"`
	CategoryOrder int    `json:"category_order"`
}

type lbManifestRelation struct {
	SourceType  string `json:"source_type"`
	TargetType  string `json:"target_type"`
	Semantics   string `json:"semantics"`
	Cardinality string `json:"cardinality"`
}

type lbManifest struct {
	SchemaVersion string            `json:"schema_version"`
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Parent        *string           `json:"parent"`
	Entries       map[string]string `json:"entries"`
	Provides      struct {
		Capabilities []string               `json:"capabilities"`
		Functions    []lbManifestFunction   `json:"functions"`
		ObjectTypes  []lbManifestObjectType `json:"object_types"`
	} `json:"provides"`
	Relations []lbManifestRelation `json:"relations"`
}

func TestLBManifestDeclaresReadOnlyCollectionContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "module.json"))
	if err != nil {
		t.Fatalf("read module.json: %v", err)
	}
	var manifest lbManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse module.json: %v", err)
	}
	if manifest.SchemaVersion != "1.0" || manifest.ID != "lb" || manifest.Type != "service" || manifest.Parent != nil {
		t.Fatalf("module header = %s/%s/%s/%v", manifest.SchemaVersion, manifest.ID, manifest.Type, manifest.Parent)
	}
	if !reflect.DeepEqual(manifest.Entries, map[string]string{"backend": "backend/register.go"}) {
		t.Fatalf("entries = %v, want only backend", manifest.Entries)
	}
	if !reflect.DeepEqual(manifest.Provides.Capabilities, []string{CapabilityInventory}) {
		t.Fatalf("capabilities = %v", manifest.Provides.Capabilities)
	}
	if len(manifest.Provides.Functions) != 1 {
		t.Fatalf("functions = %d, want 1", len(manifest.Provides.Functions))
	}
	function := manifest.Provides.Functions[0]
	if function.ID != "lb.collect" || function.Handler.Type != "capability" || function.Handler.ID != CapabilityInventory {
		t.Fatalf("function = %+v", function)
	}
	if function.SideEffect != "read" || function.Mode != "async" || function.Audience != "tool" {
		t.Fatalf("function side effect/mode/audience = %s/%s/%s", function.SideEffect, function.Mode, function.Audience)
	}
	if function.Category != "collection" || function.CategoryTitle != "采集" || function.CategoryOrder != 20 {
		t.Fatalf("function category = %s/%s/%d", function.Category, function.CategoryTitle, function.CategoryOrder)
	}
	objectNames := make([]string, 0, len(manifest.Provides.ObjectTypes))
	for _, objectType := range manifest.Provides.ObjectTypes {
		if !strings.HasPrefix(objectType.Name, "lb_") {
			t.Fatalf("object type %q lacks lb_ prefix", objectType.Name)
		}
		if objectType.Category != "resource" || objectType.CategoryTitle != "资源" || objectType.CategoryOrder != 10 {
			t.Fatalf("object type %q category = %s/%s/%d", objectType.Name, objectType.Category, objectType.CategoryTitle, objectType.CategoryOrder)
		}
		if objectType.DisplayName == "" || objectType.Identity == "" {
			t.Fatalf("object type %q missing display_name/identity", objectType.Name)
		}
		objectNames = append(objectNames, objectType.Name)
	}
	wantObjects := []string{
		ObjectTypeInstance, ObjectTypeVirtualService, ObjectTypeRealServer, ObjectTypeHealthMonitor, ObjectTypeListener,
	}
	if !reflect.DeepEqual(objectNames, wantObjects) {
		t.Fatalf("object types = %v, want %v", objectNames, wantObjects)
	}
	if !reflect.DeepEqual(function.SubjectTypes, wantObjects) {
		t.Fatalf("subject_types = %v, want declared object types", function.SubjectTypes)
	}
	wantRelations := []lbManifestRelation{
		{SourceType: ObjectTypeInstance, TargetType: ObjectTypeVirtualService, Semantics: RelationContains, Cardinality: "one_to_many"},
		{SourceType: ObjectTypeVirtualService, TargetType: ObjectTypeRealServer, Semantics: RelationContains, Cardinality: "one_to_many"},
		{SourceType: ObjectTypeVirtualService, TargetType: ObjectTypeListener, Semantics: RelationExposes, Cardinality: "one_to_many"},
		{SourceType: ObjectTypeVirtualService, TargetType: ObjectTypeHealthMonitor, Semantics: RelationUses, Cardinality: "one_to_many"},
		{SourceType: ObjectTypeHealthMonitor, TargetType: ObjectTypeRealServer, Semantics: RelationMonitors, Cardinality: "one_to_many"},
	}
	if !reflect.DeepEqual(manifest.Relations, wantRelations) {
		t.Fatalf("relations = %+v, want %+v", manifest.Relations, wantRelations)
	}
}
