package manifest

import "testing"

func TestLoadProjectTree(t *testing.T) {
	registry, err := Load("../../../..")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(registry.Capabilities) != 9 {
		t.Fatalf("capabilities = %d, want 9", len(registry.Capabilities))
	}
	if _, ok := registry.Capabilities["cluster.k8s.cert-replace"]; !ok {
		t.Fatal("cert-replace capability not loaded")
	}
	if _, ok := registry.Nodes["platform"]; !ok {
		t.Fatal("platform node not loaded")
	}
}
