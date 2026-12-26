package backend

import (
	"sort"
	"strings"
	"unicode"

	netcommands "ops-platform/platform/modules/net/commands"
)

var loadedCatalog = netcommands.MustLoad()

// QueryFamilies returns the capability family names in canonical order.
func QueryFamilies() []string {
	return append([]string(nil), loadedCatalog.Families...)
}

// CanonicalCommand normalizes a command label for allowlist comparison. It
// never executes or interpolates the label into a command line.
func CanonicalCommand(raw string) string {
	return strings.Join(strings.Fields(strings.ToLower(raw)), " ")
}

var allowedQuerySet = buildAllowedQuerySet()
var allowedQueries = sortedKeys(allowedQuerySet)

func buildAllowedQuerySet() map[string]bool {
	set := map[string]bool{}
	vendors := make([]string, 0, len(loadedCatalog.Dialects))
	for vendor := range loadedCatalog.Dialects {
		vendors = append(vendors, vendor)
	}
	sort.Strings(vendors)
	for _, vendor := range vendors {
		dialect := loadedCatalog.Dialects[vendor]
		for _, family := range loadedCatalog.Families {
			for _, def := range dialect.Queries[family] {
				set[def.Command] = true
			}
		}
	}
	return set
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// AllowedQueries returns the static read-only query allowlist.
func AllowedQueries() []string { return append([]string(nil), allowedQueries...) }

// DialectQueries returns the static query definitions for one vendor/family.
func DialectQueries(vendor, family string) []string {
	dialect, ok := loadedCatalog.Dialects[vendor]
	if !ok {
		return nil
	}
	defs := dialect.Queries[family]
	result := make([]string, 0, len(defs))
	for _, def := range defs {
		result = append(result, def.Command)
	}
	return result
}

// Dialect returns the CLI dialect verb (display or show) for a vendor.
func Dialect(vendor string) string {
	return loadedCatalog.Dialects[vendor].Dialect
}

func hasUnsafeCommandChars(raw string) bool {
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' {
			continue
		}
		return true
	}
	return false
}

// IsAllowedQuery reports whether raw is exactly one of the declarative
// read-only queries after case and whitespace normalization.
func IsAllowedQuery(raw string) bool {
	if strings.TrimSpace(raw) == "" || hasUnsafeCommandChars(raw) {
		return false
	}
	return allowedQuerySet[CanonicalCommand(raw)]
}

var forbiddenTokens = map[string]bool{
	"configure": true, "config": true, "configuration": true, "commit": true,
	"save": true, "undo": true, "reset": true, "clear": true, "reboot": true,
	"shutdown": true, "delete": true, "erase": true, "format": true, "write": true,
	"rollback": true, "copy": true, "move": true, "rename": true, "create": true,
	"modify": true, "set": true, "apply": true, "upgrade": true, "install": true,
	"remove": true, "uninstall": true, "reload": true, "poweroff": true, "kill": true,
	"terminate": true, "acl": true, "account": true, "user": true, "users": true,
	"username": true, "password": true, "passwd": true, "pwd": true, "passphrase": true,
	"secret": true, "secrets": true, "token": true, "key": true, "keys": true,
	"certificate": true, "aaa": true, "radius": true, "tacacs": true, "snmp": true,
	"community": true, "tftp": true, "ftp": true, "scp": true, "sftp": true,
	"ssh": true, "telnet": true, "terminal": true, "screen": true, "paging": true,
	"more": true, "quit": true, "exit": true, "return": true, "enable": true,
	"disable": true, "debug": true, "factory": true, "startup": true, "replace": true,
	"no": true, "n": true, "y": true, "yes": true, "sh": true, "bash": true,
	"shell": true, "exec": true, "run": true, "su": true, "sudo": true,
	"download": true, "upload": true, "backup": true, "restore": true, "import": true,
	"export": true, "mount": true, "unmount": true, "chmod": true, "chown": true,
	"view": true, "systemview": true,
}

var forbiddenPhrases = []string{
	"system view", "configure terminal", "screen length", "terminal length",
	"factory reset", "write memory", "startup config", "running config",
	"saved configuration", "saved config", "current configuration",
}

func normalizeWords(raw string) string {
	var b strings.Builder
	lastSpace := true
	for _, r := range strings.ToLower(raw) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastSpace = false
			continue
		}
		if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

// ForbiddenCommand is the negative read-only guard. It flags write verbs,
// configuration/account/credential words, pagination controls and shell or
// control characters. A flagged command label is never executed or echoed.
func ForbiddenCommand(raw string) bool {
	if raw == "" {
		return false
	}
	if hasUnsafeCommandChars(raw) {
		return true
	}
	normalized := normalizeWords(raw)
	padded := " " + normalized + " "
	for _, phrase := range forbiddenPhrases {
		if strings.Contains(padded, " "+phrase+" ") {
			return true
		}
	}
	for _, token := range strings.Fields(normalized) {
		if forbiddenTokens[token] {
			return true
		}
	}
	return false
}
