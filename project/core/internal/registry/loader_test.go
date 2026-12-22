package registry

import "testing"

func TestLoadProjectTree(t *testing.T) {
	registry, err := Load("../..")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(registry.Capabilities) != 8 {
		t.Fatalf("features = %d, want 8", len(registry.Capabilities))
	}
	if _, ok := registry.Capabilities["platform.module.cluster.k8s.cert.replace"]; !ok {
		t.Fatal("cert.replace feature not loaded")
	}
	if _, ok := registry.Nodes[""]; !ok {
		t.Fatal("platform node not loaded")
	}
	if _, ok := registry.Nodes["module/server/bmc"]; !ok {
		t.Fatal("module/server/bmc node not loaded")
	}
}
