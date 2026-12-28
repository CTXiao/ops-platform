package registry

import (
	"encoding/json"
	"strings"
	"testing"
)

func testCredentialTypeManifest(moduleID, credentialID, title string) string {
	return `{"schema_version":"5","id":"` + moduleID + `","type":"service","version":"1.0.0","display_name":"` + moduleID + `","extension":{"access":{"credential_types":[{"id":"` + credentialID + `","title":"` + title + `","fields":[{"name":"username","required":true}]}]}}}`
}

func TestLoadRejectsDuplicateCredentialTypeIDOrTitle(t *testing.T) {
	cases := []struct {
		name    string
		first   string
		second  string
		wantErr string
	}{
		{name: "duplicate id", first: testCredentialTypeManifest("one", "dup", "Alpha"), second: testCredentialTypeManifest("two", "dup", "Beta"), wantErr: "duplicate credential type id"},
		{name: "duplicate title", first: testCredentialTypeManifest("one", "one_type", "Same"), second: testCredentialTypeManifest("two", "two_type", "Same"), wantErr: "duplicate credential type title"},
		{name: "empty id", first: testCredentialTypeManifest("one", "", "Empty"), second: testCredentialTypeManifest("two", "two_type", "Two"), wantErr: "credential type id is empty"},
		{name: "empty title", first: testCredentialTypeManifest("one", "one_type", ""), second: testCredentialTypeManifest("two", "two_type", "Two"), wantErr: "title is empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeManifest(t, root, "modules/one/module.json", tc.first)
			writeManifest(t, root, "modules/two/module.json", tc.second)
			_, err := Load(root)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Load error = %v, want containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestProjectCredentialTypeTitlesAreShortAndUnique(t *testing.T) {
	reg, err := Load("../../..")
	if err != nil {
		t.Fatalf("Load project: %v", err)
	}
	want := map[string]string{
		"os": "操作系统", "service": "服务", "network_device": "网络设备", "web": "Web",
		"ipmi": "IPMI", "virt_readonly": "虚拟化", "openstack_readonly": "OpenStack", "k8s_kubeconfig_readonly": "Kubernetes",
	}
	got := map[string]string{}
	titles := map[string]string{}
	for _, node := range reg.Nodes {
		raw, ok := node.Extension["access"]
		if !ok {
			continue
		}
		var decl accessCredentialTypeDecl
		encoded, _ := json.Marshal(raw)
		if err := json.Unmarshal(encoded, &decl); err != nil {
			t.Fatalf("%s: %v", node.ID, err)
		}
		for _, item := range decl.CredentialTypes {
			if _, exists := got[item.ID]; exists {
				t.Fatalf("duplicate credential type id %q", item.ID)
			}
			got[item.ID] = item.Title
			if previous, exists := titles[item.Title]; exists {
				t.Fatalf("duplicate title %q in %s and %s", item.Title, previous, item.ID)
			}
			titles[item.Title] = item.ID
		}
	}
	if len(got) != len(want) {
		t.Fatalf("credential types = %v, want %v", got, want)
	}
	for id, title := range want {
		if got[id] != title {
			t.Fatalf("credential type %s title = %q, want %q", id, got[id], title)
		}
	}
}
