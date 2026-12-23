package backend

import (
	"context"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/recipe"
	"ops-platform/platform/core/api/storage"
)

type dirResolver struct{ dir string }

func (r dirResolver) Dir(string) (string, error) { return r.dir, nil }

type fakeStore struct{ assets []storage.Asset }

func (f *fakeStore) UpsertObjectType(context.Context, storage.ObjectType) error { return nil }
func (f *fakeStore) GetObjectType(context.Context, string) (*storage.ObjectType, error) {
	return nil, storage.ErrNotFound
}
func (f *fakeStore) ListObjectTypes(context.Context) ([]storage.ObjectType, error) { return nil, nil }
func (f *fakeStore) DeleteObjectType(context.Context, string) error                { return nil }
func (f *fakeStore) UpsertAsset(_ context.Context, value storage.Asset) error {
	f.assets = append(f.assets, value)
	return nil
}
func (f *fakeStore) GetAsset(context.Context, string) (*storage.Asset, error) {
	return nil, storage.ErrNotFound
}
func (f *fakeStore) ListAssets(context.Context, string) ([]storage.Asset, error)  { return nil, nil }
func (f *fakeStore) DeleteAsset(context.Context, string) error                    { return nil }
func (f *fakeStore) UpsertAssociation(context.Context, storage.Association) error { return nil }
func (f *fakeStore) GetAssociation(context.Context, string) (*storage.Association, error) {
	return nil, storage.ErrNotFound
}
func (f *fakeStore) ListAssociations(context.Context, string) ([]storage.Association, error) {
	return nil, nil
}
func (f *fakeStore) DeleteAssociation(context.Context, string) error { return nil }

type stubRunner struct{}

func (stubRunner) Run(_ context.Context, command string, _ map[string]string) ([]byte, error) {
	switch {
	case strings.Contains(command, "SELECT VERSION()"):
		return []byte("8.0.36\t3306\tdb1\n"), nil
	case strings.Contains(command, "SHOW GLOBAL VARIABLES"):
		return []byte("max_connections\t151\nversion_comment\tMySQL Community\n"), nil
	}
	return nil, nil
}

func TestMySQLRecipeOffline(t *testing.T) {
	store := &fakeStore{}
	handler, err := recipe.New(dirResolver{dir: ".."}, "service.mysql", "commands/inventory.yaml", store, recipe.WithRunner(stubRunner{}))
	if err != nil {
		t.Fatalf("recipe.New: %v", err)
	}
	result, err := handler.Handle(context.Background(), capapi.Request{ExecutionID: "exec-1", Input: []byte(`{"host":"db1"}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	outputs := result.Output.(map[string]any)
	version := outputs["version"].(map[string]any)
	if version["version"] != "8.0.36" || version["port"] != "3306" {
		t.Fatalf("version = %+v", version)
	}
	if len(store.assets) != 1 {
		t.Fatalf("assets = %d", len(store.assets))
	}
	asset := store.assets[0]
	if asset.IdentityKey != "db1:3306" || asset.IP != "db1" || asset.Version != "8.0.36" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	if asset.Labels["port"] != "3306" {
		t.Fatalf("labels = %+v", asset.Labels)
	}
}
