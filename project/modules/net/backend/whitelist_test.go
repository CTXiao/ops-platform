package backend

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	netcommands "ops-platform/platform/modules/net/commands"
)

func TestDeclarativeQueryCatalogIsReadOnlyAndComplete(t *testing.T) {
	catalog := netcommands.MustLoad()
	if catalog.Spec != netcommands.SpecVersion {
		t.Fatalf("spec = %q", catalog.Spec)
	}
	wantFamilies := []string{"version", "device", "board", "interface", "aggregate", "lldp", "route", "alarm", "resources"}
	if !reflect.DeepEqual(catalog.Families, wantFamilies) {
		t.Fatalf("families = %v, want %v", catalog.Families, wantFamilies)
	}
	if !reflect.DeepEqual(QueryFamilies(), wantFamilies) {
		t.Errorf("QueryFamilies = %v", QueryFamilies())
	}
	wantDialects := map[string]string{
		"huawei": "display", "h3c": "display", "zte": "show", "ruijie": "show", "dptech": "show",
	}
	if len(catalog.Dialects) != len(wantDialects) {
		t.Fatalf("dialects = %d, want %d", len(catalog.Dialects), len(wantDialects))
	}
	commandRE := regexp.MustCompile(`^(display|show) [a-z0-9][a-z0-9 -]*$`)
	seen := map[string]bool{}
	for vendor, wantDialect := range wantDialects {
		dialect, ok := catalog.Dialects[vendor]
		if !ok {
			t.Errorf("dialect %q missing", vendor)
			continue
		}
		if dialect.Dialect != wantDialect || Dialect(vendor) != wantDialect {
			t.Errorf("%s dialect = %q, want %q", vendor, dialect.Dialect, wantDialect)
		}
		answerQueryCount := 0
		for _, family := range wantFamilies {
			defs := dialect.Queries[family]
			if len(defs) == 0 {
				t.Errorf("%s lacks static queries for family %q", vendor, family)
				continue
			}
			if got := DialectQueries(vendor, family); len(got) != len(defs) {
				t.Errorf("DialectQueries(%s,%s) = %v", vendor, family, got)
			}
			for _, def := range defs {
				command := def.Command
				answerQueryCount++
				if !commandRE.MatchString(command) {
					t.Errorf("%s/%s command %q does not use only query verb and safe tokens", vendor, family, command)
				}
				if !strings.HasPrefix(command, wantDialect+" ") {
					t.Errorf("%s/%s command %q does not use dialect %q", vendor, family, command, wantDialect)
				}
				if CanonicalCommand(command) != command || !IsAllowedQuery(command) {
					t.Errorf("%s/%s command %q is not in the positive allowlist", vendor, family, command)
				}
				if ForbiddenCommand(command) {
					t.Errorf("%s/%s command %q triggers the read-only negative guard", vendor, family, command)
				}
				if !seen[command] {
					seen[command] = true
				}
			}
		}
		if answerQueryCount < len(wantFamilies) {
			t.Errorf("%s query count = %d", vendor, answerQueryCount)
		}
	}
	allowed := AllowedQueries()
	if len(allowed) != len(seen) {
		t.Errorf("AllowedQueries = %d, catalog union = %d", len(allowed), len(seen))
	}
	if !sort.StringsAreSorted(allowed) {
		t.Errorf("AllowedQueries is not sorted: %v", allowed)
	}
	for _, command := range allowed {
		if !seen[command] || !IsAllowedQuery(command) || ForbiddenCommand(command) {
			t.Errorf("allowlist entry %q inconsistent", command)
		}
	}
	raw := strings.ToLower(string(netcommands.Raw()))
	if strings.Contains(raw, "") {
		t.Errorf("declarative catalog raw data contains a carriage return")
	}
	for _, banned := range []string{
		"system-view", "configure", "commit", "save", "undo", "reset", "clear",
		"reboot", "shutdown", "delete", "erase", "format", "rollback", "write",
		"password", "passwd", "token", "secret", "terminal", "screen-length",
		"paging", "more", "aaa", "acl", "snmp",
	} {
		pattern := regexp.MustCompile("\b" + regexp.QuoteMeta(banned) + "\b")
		if pattern.MatchString(raw) {
			t.Errorf("declarative catalog raw data contains banned token %q", banned)
		}
	}
	for _, banned := range []string{"--more--", "|", ";"} {
		if strings.Contains(raw, banned) {
			t.Errorf("declarative catalog raw data contains banned literal %q", banned)
		}
	}
}

func TestWhitelistGuardRejectsWriteAndInjectionCommands(t *testing.T) {
	forbidden := []string{
		"system-view", "system view", "configure terminal", "configure", "commit", "save",
		"save configuration", "undo interface", "reset counters", "clear arp-cache", "reboot",
		"shutdown interface gigabitethernet0/0/1", "display current-configuration",
		"show running-config", "display startup", "write memory", "delete flash:/x",
		"format flash:", "factory-reset", "screen-length 0 temporary", "terminal length 0",
		"quit", "exit", "return", "--More--", "display version --more--",
		"display version | save", "display version | include up", "display version; reboot",
		"display version && reboot", "display version\nsave", "display version\tsave",
		"display version\tinclude", "display version > file", "display version `reboot`",
		"display version $(reboot)", "local-user admin password cipher x",
		"snmp-agent community write public", "acl number 2000", "display version:",
		"display version, save", "system-view ; commit", "save | reboot",
	}
	for _, command := range forbidden {
		if !ForbiddenCommand(command) {
			t.Errorf("ForbiddenCommand(%q) = false, want true", command)
		}
		if IsAllowedQuery(command) {
			t.Errorf("IsAllowedQuery(%q) = true, want false", command)
		}
	}
	benignUnlisted := []string{
		"display current-time", "show clock", "display ntp-service status",
		"show interface counters", "display version extra",
	}
	for _, command := range benignUnlisted {
		if ForbiddenCommand(command) {
			t.Errorf("ForbiddenCommand(%q) = true, want false for benign unlisted query", command)
		}
		if IsAllowedQuery(command) {
			t.Errorf("IsAllowedQuery(%q) = true, want false for unlisted query", command)
		}
	}
	if !IsAllowedQuery("  DISPLAY   VERSION ") {
		t.Errorf("case/whitespace normalized allowlist lookup failed")
	}
	if !IsAllowedQuery("show aggregatePort summary") {
		t.Errorf("case normalized aggregateport lookup failed")
	}
	if IsAllowedQuery("display version\n") || IsAllowedQuery("") || IsAllowedQuery("display version extra") {
		t.Errorf("allowlist accepted unsafe or unlisted input")
	}
	if ForbiddenCommand("") {
		t.Errorf("empty key must not be classified as forbidden")
	}
}

func TestProductionCodeOnlyUsesPublicPackagesAndStdlib(t *testing.T) {
	directories := []string{"../backend", "../commands"}
	allowedModulePrefixes := []string{
		"ops-platform/platform/core/api/",
		"ops-platform/platform/modules/net/commands",
	}
	count := 0
	for _, directory := range directories {
		entries, err := os.ReadDir(directory)
		if err != nil {
			t.Fatalf("read %s: %v", directory, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			count++
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(directory, name), nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", name, err)
			}
			for _, imported := range file.Imports {
				path, err := strconv.Unquote(imported.Path.Value)
				if err != nil {
					t.Fatalf("import path in %s: %v", name, err)
				}
				if path == "net" || strings.HasPrefix(path, "net/") || path == "os/exec" ||
					path == "database/sql" || strings.Contains(path, "core/internal") {
					t.Errorf("%s imports forbidden production dependency %q", name, path)
				}
				if strings.Contains(path, ".") {
					allowed := false
					for _, prefix := range allowedModulePrefixes {
						if strings.HasPrefix(path, prefix) {
							allowed = true
							break
						}
					}
					if !allowed {
						t.Errorf("%s imports disallowed non-stdlib package %q", name, path)
					}
				}
			}
		}
	}
	if count == 0 {
		t.Fatal("no production Go files were scanned")
	}
}

func TestInputSchemaHasNoInlineCredentialFields(t *testing.T) {
	inputType := reflect.TypeOf(Input{})
	for index := 0; index < inputType.NumField(); index++ {
		field := inputType.Field(index)
		name := strings.ToLower(field.Name)
		for _, banned := range []string{"password", "passwd", "secret", "token", "privatekey", "username"} {
			if strings.Contains(name, banned) {
				t.Errorf("Input has inline credential field %q", field.Name)
			}
		}
	}
}
