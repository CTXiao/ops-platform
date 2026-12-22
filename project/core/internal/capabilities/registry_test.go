package capabilities

import (
	"context"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

type stubHandler struct{}

func (stubHandler) Handle(context.Context, capapi.Request) (capapi.Result, error) {
	return capapi.Result{Summary: "ok"}, nil
}

func TestRegistryRegisterLookupAndIDs(t *testing.T) {
	registry := New()
	if err := registry.Register("server.bmc.inventory", stubHandler{}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if _, ok := registry.Lookup("server.bmc.inventory"); !ok {
		t.Fatal("Lookup missing handler")
	}
	if _, ok := registry.Lookup("  server.bmc.inventory  "); !ok {
		t.Fatal("Lookup must trim whitespace like Register")
	}
	if _, ok := registry.Lookup(""); ok {
		t.Fatal("Lookup of empty id must miss")
	}
	if ids := registry.IDs(); len(ids) != 1 || ids[0] != "server.bmc.inventory" {
		t.Fatalf("IDs = %v", ids)
	}
}

func TestRegistryTrimsIDsOnRegisterAndLookup(t *testing.T) {
	registry := New()
	if err := registry.Register("  server.bmc.inventory  ", stubHandler{}); err != nil {
		t.Fatalf("Register with whitespace: %v", err)
	}
	if _, ok := registry.Lookup("server.bmc.inventory"); !ok {
		t.Fatal("Lookup without whitespace must hit")
	}
	if _, ok := registry.Lookup("  server.bmc.inventory  "); !ok {
		t.Fatal("Lookup with whitespace must hit")
	}
	if ids := registry.IDs(); len(ids) != 1 || ids[0] != "server.bmc.inventory" {
		t.Fatalf("IDs after whitespace Register = %v", ids)
	}
	if err := registry.Register(" server.bmc.inventory ", stubHandler{}); err == nil {
		t.Fatal("duplicate after trim must fail")
	}
}

func TestRegistryRejectsDuplicatesAndEmpty(t *testing.T) {
	registry := New()
	if err := registry.Register("server.bmc.inventory", stubHandler{}); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	if err := registry.Register("server.bmc.inventory", stubHandler{}); err == nil {
		t.Fatal("duplicate capability must fail")
	}
	if err := registry.Register("", stubHandler{}); err == nil {
		t.Fatal("empty capability must fail")
	}
	if err := registry.Register("server.bmc.other", nil); err == nil {
		t.Fatal("nil handler must fail")
	}
}
