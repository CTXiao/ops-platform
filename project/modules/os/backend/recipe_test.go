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
	case strings.Contains(command, "os-release"):
		return []byte("NAME=\"Kylin\"\nVERSION_ID=\"10\"\nID=kylin\n"), nil
	case strings.Contains(command, "uname -r"):
		return []byte("5.10.0\n"), nil
	case strings.Contains(command, "uname -m"):
		return []byte("x86_64\n"), nil
	case strings.Contains(command, "hostname"):
		return []byte("node1\n"), nil
	}
	return nil, nil
}

func TestOSRecipeOffline(t *testing.T) {
	store := &fakeStore{}
	handler, err := recipe.New(dirResolver{dir: ".."}, "os", "commands/inventory.yaml", store, recipe.WithRunner(stubRunner{}))
	if err != nil {
		t.Fatalf("recipe.New: %v", err)
	}
	result, err := handler.Handle(context.Background(), capapi.Request{ExecutionID: "exec-1", Input: []byte(`{}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	outputs := result.Output.(map[string]any)
	release := outputs["release"].(map[string]any)
	if release["name"] != "Kylin" || release["version_id"] != "10" {
		t.Fatalf("release = %+v", release)
	}
	if len(store.assets) != 1 {
		t.Fatalf("assets = %d", len(store.assets))
	}
	asset := store.assets[0]
	if !strings.EqualFold(asset.IdentityKey, "node1") || asset.OS != "Kylin" || asset.Version != "10" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	if asset.Labels["kernel"] != "5.10.0" || asset.Labels["arch"] != "x86_64" {
		t.Fatalf("labels = %+v", asset.Labels)
	}
}
