package build

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanValidatesObjectMatchSignals(t *testing.T) {
	cases := []struct {
		name  string
		match any
		want  string
	}{
		{"empty", map[string]any{"signals": []string{}}, "match.signals must not be empty"},
		{"invalid", map[string]any{"signals": []string{"BMC"}}, "invalid match signal"},
		{"duplicate", map[string]any{"signals": []string{"bmc", "bmc"}}, "repeats match signal"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			decl := objectTypeDecl("server", "serial")
			decl["match"] = testCase.match
			writeModule(t, root, "modules/a", registryModule("a", []any{decl}, nil))
			scanError(t, root, testCase.want)
		})
	}
	root := t.TempDir()
	decl := objectTypeDecl("server", "serial")
	decl["match"] = map[string]any{"signals": []string{"bmc", "ipmi"}}
	writeModule(t, root, "modules/a", registryModule("a", []any{decl}, nil))
	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("valid match declaration rejected: %v", err)
	}
	got := plan.Modules["a"].Provides.ObjectTypes[0]
	if got.Match == nil || len(got.Match.Signals) != 2 {
		t.Fatalf("match not decoded: %+v", got.Match)
	}
}

func TestScanRequiresWorkflowActionScope(t *testing.T) {
	for _, testCase := range []struct{ name, scope, want string }{
		{"missing", "", "action_scope must be onboarding or project"},
		{"unknown", "workspace", "action_scope must be onboarding or project"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			writeOrchestration(t, root, "k8s", "cert", nil)
			path := filepath.Join(root, "orchestrations", "k8s", "children", "cert", "workflow.yaml")
			raw := "schema_version: \"1.0\"\nid: k8s.cert\ntitle: Test\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\nsubject_types: []\n"
			if testCase.scope != "" {
				raw += "action_scope: " + testCase.scope + "\n"
			}
			raw += "inputs: []\nsteps:\n  - id: health\n    title: Health\n    function: k8s.cert.health\n    outputs: [ok]\n"
			if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
				t.Fatalf("write workflow: %v", err)
			}
			scanError(t, root, testCase.want)
		})
	}
}

func TestScanAcceptsProjectActionScope(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", nil)
	path := filepath.Join(root, "orchestrations", "k8s", "children", "cert", "workflow.yaml")
	raw := "schema_version: \"1.0\"\nid: k8s.cert\ntitle: Test\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\nsubject_types: []\naction_scope: project\ninputs: []\nsteps:\n  - id: health\n    title: Health\n    function: k8s.cert.health\n    outputs: [ok]\n"
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
	if _, err := Scan(root); err != nil {
		t.Fatalf("project action scope rejected: %v", err)
	}

}
