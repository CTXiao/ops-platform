package access_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
)

func TestManualCredentialInternalNameIsGeneratedUniqueImmutableAndPrivate(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	first, err := f.service.UpsertCredential(ctx, fixtureProjectID, "", accessapi.CredentialInput{
		TypeID: "os", Fields: map[string]string{"username": "first-user", "password": "first-secret"}, RangeIDs: []string{f.rangeID},
	}, f.types, f.configSource)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	second, err := f.service.UpsertCredential(ctx, fixtureProjectID, "", accessapi.CredentialInput{
		TypeID: "os", Fields: map[string]string{"username": "second-user", "password": "second-secret"},
	}, f.types, f.configSource)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}
	storedFirst, err := f.memory.GetCredential(ctx, fixtureProjectID, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	storedSecond, err := f.memory.GetCredential(ctx, fixtureProjectID, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(storedFirst.Name) == "" || strings.TrimSpace(storedSecond.Name) == "" {
		t.Fatalf("internal names must be generated: %q %q", storedFirst.Name, storedSecond.Name)
	}
	if storedFirst.Name == storedSecond.Name {
		t.Fatalf("internal names collide: %q", storedFirst.Name)
	}
	if strings.Contains(storedFirst.Name, "first-user") || strings.Contains(storedFirst.Name, "first-secret") {
		t.Fatalf("internal name must not derive from user-supplied fields: %q", storedFirst.Name)
	}
	updated, err := f.service.UpsertCredential(ctx, fixtureProjectID, first.ID, accessapi.CredentialInput{
		TypeID: "os", Fields: map[string]string{"username": "first-user-renamed", "password": "rotated-secret"}, RangeIDs: []string{f.rangeID},
	}, f.types, f.configSource)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	storedAgain, err := f.memory.GetCredential(ctx, fixtureProjectID, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedAgain.Name != storedFirst.Name || updated.MaterialRevision != 2 {
		t.Fatalf("update changed internal name or revision: before=%q after=%q view=%+v", storedFirst.Name, storedAgain.Name, updated)
	}
	encoded, err := json.Marshal(updated)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "\"name\"") || strings.Contains(string(encoded), storedFirst.Name) {
		t.Fatalf("credential view leaked internal name: %s", encoded)
	}
}

func TestConcurrentManualCredentialCreateGeneratesUniqueInternalNames(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	const workers = 24
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	views := make(chan accessapi.CredentialView, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			view, err := f.service.UpsertCredential(ctx, fixtureProjectID, "", accessapi.CredentialInput{
				TypeID: "os",
				Fields: map[string]string{"username": fmt.Sprintf("parallel-user-%d", index), "password": fmt.Sprintf("parallel-secret-%d-value", index)},
			}, f.types, f.configSource)
			if err != nil { errs <- err; return }
			views <- view
		}(i)
	}
	wg.Wait()
	close(errs)
	close(views)
	for err := range errs { t.Fatalf("concurrent create: %v", err) }
	count := 0
	ids := map[string]bool{}
	for view := range views {
		count += 1
		if _, duplicate := ids[view.ID]; duplicate { t.Fatalf("duplicate view id %q", view.ID) }
		ids[view.ID] = true
	}
	if count != workers { t.Fatalf("created %d of %d credentials", count, workers) }
	stored, err := f.memory.ListCredentials(ctx, fixtureProjectID)
	if err != nil { t.Fatal(err) }
	if len(stored) != workers { t.Fatalf("stored %d credentials, want %d", len(stored), workers) }
	names := map[string]bool{}
	for _, item := range stored {
		if strings.TrimSpace(item.Name) == "" { t.Fatal("concurrent create produced empty internal name") }
		if names[item.Name] { t.Fatalf("duplicate internal name %q", item.Name) }
		names[item.Name] = true
	}
}
