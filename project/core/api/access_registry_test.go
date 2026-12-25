package api

import (
	"strings"
	"testing"

	"ops-platform/platform/core/internal/registry"
)

func TestAccessCatalogUsesManifestPathKeys(t *testing.T) {
	tree, err := registry.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{Registry: tree}
	types := server.credentialTypes()
	found := false
	for _, item := range types {
		if item.ID == "ipmi" {
			found = true
			if item.ModuleID != "server.bmc" || strings.Join(item.ModulePath, ">") != "server>server.bmc" || item.Version == "" {
				t.Fatalf("ipmi projection = %+v", item)
			}
		}
	}
	if !found {
		t.Fatal("ipmi type missing from real registry")
	}
}
