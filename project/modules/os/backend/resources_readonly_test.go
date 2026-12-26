package backend

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestOSResourcesReadOnlyWhitelistAndStaticScan(t *testing.T) {
	expected := []ObservationSource{
		{Key: "os_release", Commands: []string{"cat /etc/os-release"}},
		{Key: "uname", Commands: []string{"uname -srm"}},
		{Key: "lscpu", Commands: []string{"lscpu"}},
		{Key: "meminfo", Commands: []string{"cat /proc/meminfo"}},
		{Key: "lsblk", Commands: []string{"lsblk -b -P -o NAME,TYPE,SIZE,FSTYPE,MOUNTPOINT,PKNAME"}},
		{Key: "lvm", Commands: []string{"lvm fullreport --reportformat json --units b --nosuffix"}},
		{Key: "df", Commands: []string{"df -P -B1 -T"}},
		{Key: "ip", Commands: []string{"ip -o addr show"}},
		{Key: "route", Commands: []string{"ip -o route show", "ip -6 -o route show"}},
		{Key: "systemctl", Commands: []string{"systemctl list-units --type=service --all --no-legend --no-pager --plain"}},
		{Key: "rpm", Commands: []string{"rpm -qa --qf '%{NAME} %{VERSION}-%{RELEASE}\n'"}},
		{Key: "dpkg", Commands: []string{"dpkg-query -W -f='${Package} ${Version}\n'"}},
		{Key: "ss", Commands: []string{"ss -H -lntupn"}},
		{Key: "lsmod", Commands: []string{"lsmod"}},
	}
	if !reflect.DeepEqual(resourceSources, expected) {
		t.Fatalf("read-only whitelist changed: got=%#v want=%#v", resourceSources, expected)
	}

	allowedBinaries := map[string]bool{
		"cat": true, "uname": true, "lscpu": true, "lsblk": true, "lvm": true,
		"df": true, "ip": true, "systemctl": true, "rpm": true, "dpkg-query": true,
		"ss": true, "lsmod": true,
	}
	forbiddenCommandTokens := []string{
		"sudo", "apt-get", "apt install", "apt remove", "yum install", "yum remove",
		"dnf install", "dnf remove", "zypper", "rpm -i", "rpm -e", "rpm -u", "rpm --install",
		"rpm --erase", "dpkg -i", "dpkg -r", "dpkg --install", "dpkg --remove", "dpkg --purge",
		"systemctl start", "systemctl stop", "systemctl restart", "systemctl reload",
		"systemctl enable", "systemctl disable", "systemctl mask", "systemctl unmask",
		"systemctl kill", "systemctl reboot", "systemctl poweroff", "pkill", "killall",
		"kill -", "reboot", "shutdown", "poweroff", "rm -rf", "rm -f", "chmod ", "chown ",
		"modprobe", "insmod", "rmmod", "sysctl -w", "ip link set", "ip link add", "ip link del",
		"ip addr add", "ip addr del", "ip route add", "ip route del", "mkfs", "fdisk", "parted",
		"pvcreate", "vgcreate", "lvcreate", "lvremove", "vgremove", "pvremove", "tee ", "sed -i",
		"mount -", "umount ", "dd if=", "dd of=",
	}
	shellMeta := regexp.MustCompile(`[;|&\x60<>]|\$\(`)
	for _, source := range resourceSources {
		if len(source.Commands) == 0 {
			t.Fatalf("source %s has no commands", source.Key)
		}
		for _, command := range source.Commands {
			fields := strings.Fields(command)
			if len(fields) == 0 || !allowedBinaries[fields[0]] {
				t.Errorf("command %q uses a binary outside the read-only query whitelist", command)
			}
			lowered := strings.ToLower(command)
			for _, token := range forbiddenCommandTokens {
				if strings.Contains(lowered, token) {
					t.Errorf("command %q contains forbidden token %q", command, token)
				}
			}
			if shellMeta.MatchString(command) {
				t.Errorf("command %q contains shell chaining or redirection", command)
			}
		}
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir backend: %v", err)
	}
	productionFiles := 0
	forbiddenImports := []*regexp.Regexp{
		regexp.MustCompile(`(?m)^\s*"os/exec"\s*$`),
		regexp.MustCompile(`(?m)^\s*"syscall"\s*$`),
		regexp.MustCompile(`(?m)^\s*"plugin"\s*$`),
		regexp.MustCompile(`(?m)^\s*"net/http"\s*$`),
		regexp.MustCompile(`(?m)^\s*"database/sql"\s*$`),
		regexp.MustCompile(`(?m)^\s*"os"\s*$`),
		regexp.MustCompile(`(?m)^\s*"io"\s*$`),
		regexp.MustCompile(`(?m)^\s*"io/ioutil"\s*$`),
		regexp.MustCompile(`(?m)^\s*"net"\s*$`),
	}
	forbiddenAPIs := []string{
		"exec.Command", "exec.CommandContext", "os.StartProcess", "syscall.Exec", "syscall.ForkExec",
		"os.ReadFile", "os.WriteFile", "os.Open", "os.OpenFile", "os.Create(", "os.Remove", "os.Rename",
		"os.Mkdir", "os.Chmod", "os.Chown", "os.Truncate", "os.Symlink", "ioutil.",
		"net.Dial", "http.Get", "http.Post", "http.NewRequest", ".Upsert", ".WriteArtifact",
		".RecordDiscovered", ".Secrets", ".Credentials",
	}
	forbiddenSourceTokens := []string{
		"sudo", "apt-get", "apt install", "apt remove", "yum install", "yum remove",
		"dnf install", "dnf remove", "zypper", "rpm -i", "rpm -e", "rpm -u", "rpm --install",
		"rpm --erase", "dpkg -i", "dpkg -r", "dpkg --install", "dpkg --remove", "dpkg --purge",
		"systemctl start", "systemctl stop", "systemctl restart", "systemctl reload",
		"systemctl enable", "systemctl disable", "systemctl mask", "systemctl unmask",
		"systemctl kill", "systemctl reboot", "systemctl poweroff", "pkill", "killall",
		"kill -", "reboot", "shutdown", "poweroff", "rm -rf", "rm -f", "chmod ", "chown ",
		"modprobe", "insmod", "rmmod", "sysctl -w", "ip link set", "ip link add", "ip link del",
		"ip addr add", "ip addr del", "ip route add", "ip route del", "mkfs", "fdisk", "parted",
		"pvcreate", "vgcreate", "lvcreate", "lvremove", "vgremove", "pvremove", "tee ", "sed -i",
		"mount -", "umount ", "dd if=", "dd of=", "writefile", "removeall", "startprocess",
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		productionFiles++
		raw, readErr := os.ReadFile(entry.Name())
		if readErr != nil {
			t.Fatalf("read %s: %v", entry.Name(), readErr)
		}
		source := string(raw)
		for _, pattern := range forbiddenImports {
			if pattern.MatchString(source) {
				t.Errorf("%s imports a forbidden package: %s", entry.Name(), pattern.String())
			}
		}
		lowered := strings.ToLower(source)
		for _, token := range forbiddenAPIs {
			if strings.Contains(source, token) {
				t.Errorf("%s uses forbidden API token %q", entry.Name(), token)
			}
		}
		for _, token := range forbiddenSourceTokens {
			if strings.Contains(lowered, token) {
				t.Errorf("%s contains forbidden command token %q", entry.Name(), token)
			}
		}
	}
	if productionFiles < 5 {
		t.Fatalf("expected production backend files to be scanned, got %d", productionFiles)
	}

	recipeRaw, err := os.ReadFile("../commands/inventory.yaml")
	if err != nil {
		t.Fatalf("read inventory recipe: %v", err)
	}
	recipeText := strings.ToLower(string(recipeRaw))
	for _, token := range forbiddenCommandTokens {
		if strings.Contains(recipeText, token) {
			t.Errorf("inventory recipe contains forbidden token %q", token)
		}
	}
	if strings.Contains(recipeText, "sudo") || strings.Contains(recipeText, "systemctl ") {
		t.Errorf("inventory recipe must remain read-only")
	}
}

type manifestFunction struct {
	ID      string `json:"id"`
	Handler struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	} `json:"handler"`
	Category      string   `json:"category"`
	CategoryTitle string   `json:"category_title"`
	CategoryOrder int      `json:"category_order"`
	SubjectTypes  []string `json:"subject_types"`
	Audience      string   `json:"audience"`
	SideEffect    string   `json:"side_effect"`
	Mode          string   `json:"mode"`
	Outputs       []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"outputs"`
}

func TestOSModuleManifestKeepsInventoryAndDeclaresResourcesReadOnly(t *testing.T) {
	raw, err := os.ReadFile("../module.json")
	if err != nil {
		t.Fatalf("read module.json: %v", err)
	}
	var manifest struct {
		Provides struct {
			Capabilities []string           `json:"capabilities"`
			Functions    []manifestFunction `json:"functions"`
		} `json:"provides"`
		Extension struct {
			RecipeCapabilities []string `json:"recipe_capabilities"`
			Access             struct {
				CredentialTypes []struct {
					ID     string `json:"id"`
					Fields []struct {
						Name   string `json:"name"`
						Secret bool   `json:"secret"`
					} `json:"fields"`
				} `json:"credential_types"`
			} `json:"access"`
		} `json:"extension"`
		Relations []struct {
			SourceType string `json:"source_type"`
			TargetType string `json:"target_type"`
			Semantics  string `json:"semantics"`
		} `json:"relations"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("decode module.json: %v", err)
	}
	capabilities := map[string]bool{}
	for _, capability := range manifest.Provides.Capabilities {
		capabilities[capability] = true
	}
	if !capabilities["os.inventory"] || !capabilities["os.resources"] {
		t.Fatalf("capabilities = %v", manifest.Provides.Capabilities)
	}
	if !reflect.DeepEqual(manifest.Extension.RecipeCapabilities, []string{"os.inventory"}) {
		t.Fatalf("recipe_capabilities changed: %v", manifest.Extension.RecipeCapabilities)
	}
	if len(manifest.Extension.Access.CredentialTypes) != 1 || manifest.Extension.Access.CredentialTypes[0].ID != "os" {
		t.Fatalf("credential_types changed: %+v", manifest.Extension.Access.CredentialTypes)
	}
	credentialFields := map[string]bool{}
	for _, field := range manifest.Extension.Access.CredentialTypes[0].Fields {
		credentialFields[field.Name] = field.Secret
	}
	if _, ok := credentialFields["username"]; !ok || !credentialFields["password"] {
		t.Fatalf("credential fields changed: %+v", credentialFields)
	}
	if _, ok := credentialFields["port"]; !ok {
		t.Fatalf("credential port field missing: %+v", credentialFields)
	}
	if len(manifest.Relations) != 1 || manifest.Relations[0].SourceType != "os" ||
		manifest.Relations[0].TargetType != "server" || manifest.Relations[0].Semantics != "runs_on" {
		t.Fatalf("relations changed: %+v", manifest.Relations)
	}

	functions := map[string]manifestFunction{}
	for _, function := range manifest.Provides.Functions {
		functions[function.ID] = function
	}
	inventory, ok := functions["os.collect"]
	if !ok || inventory.Handler.Type != "capability" || inventory.Handler.ID != "os.inventory" ||
		inventory.SideEffect != "write" || inventory.Category != "collection" || inventory.CategoryOrder != 20 {
		t.Fatalf("legacy os.collect changed: %+v", inventory)
	}
	resources, ok := functions["os.collect_resources"]
	if !ok {
		t.Fatalf("os.collect_resources is missing: %+v", functions)
	}
	if resources.Handler.Type != "capability" || resources.Handler.ID != "os.resources" {
		t.Fatalf("resources handler = %+v", resources.Handler)
	}
	if resources.SideEffect != "read" || resources.Audience != "tool" || resources.Mode != "async" {
		t.Fatalf("resources side_effect/audience/mode = %s/%s/%s", resources.SideEffect, resources.Audience, resources.Mode)
	}
	if resources.Category != "collection" || resources.CategoryTitle != "采集" || resources.CategoryOrder != 20 {
		t.Fatalf("resources category = %s/%s/%d", resources.Category, resources.CategoryTitle, resources.CategoryOrder)
	}
	if !reflect.DeepEqual(resources.SubjectTypes, []string{"os"}) {
		t.Fatalf("resources subject_types = %v", resources.SubjectTypes)
	}
	outputNames := map[string]string{}
	for _, field := range resources.Outputs {
		outputNames[field.Name] = field.Type
	}
	for _, required := range []string{"objects", "relations", "evidence", "status", "static", "dynamic", "sources", "degradations"} {
		if _, exists := outputNames[required]; !exists {
			t.Fatalf("resources outputs missing %q: %v", required, outputNames)
		}
	}
	if outputNames["objects"] != "object[]" || outputNames["relations"] != "relation[]" || outputNames["evidence"] != "evidence_id[]" {
		t.Fatalf("resources primary output types = %v", outputNames)
	}

	fixturesRaw, err := os.ReadFile("../fixtures.json")
	if err != nil {
		t.Fatalf("read fixtures.json: %v", err)
	}
	var fixtures struct {
		Capabilities map[string]json.RawMessage `json:"capabilities"`
	}
	if err := json.Unmarshal(fixturesRaw, &fixtures); err != nil {
		t.Fatalf("decode fixtures.json: %v", err)
	}
	if _, ok := fixtures.Capabilities["os.inventory"]; !ok {
		t.Fatalf("inventory fixture missing")
	}
	if _, ok := fixtures.Capabilities["os.resources"]; !ok {
		t.Fatalf("resources fixture missing")
	}
}
