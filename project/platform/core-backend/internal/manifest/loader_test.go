package manifest

import "testing"

func TestLoadProjectTree(t *testing.T) {
	registry, err := Load("../../..")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(registry.Capabilities) != 9 {
		t.Fatalf("features = %d, want 9", len(registry.Capabilities))
	}
	if _, ok := registry.Capabilities["platform.mod-cluster-k8s.cert-replace.replace"]; !ok {
		t.Fatal("cert-replace feature not loaded")
	}
	if _, ok := registry.Nodes[""]; !ok {
		t.Fatal("platform node not loaded")
	}
	if _, ok := registry.Nodes["mod-server-bmc"]; !ok {
		t.Fatal("mod-server-bmc node not loaded")
	}
}
