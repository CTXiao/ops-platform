package backend

import (
	"regexp"
	"strconv"
	"strings"
)

// degradationList de-duplicates explicit degradation entries deterministically.
type degradationList struct {
	items []Degradation
	seen  map[string]bool
}

func (d *degradationList) add(scope, status, reason string) {
	if d.seen == nil {
		d.seen = make(map[string]bool)
	}
	key := scope + "|" + status + "|" + reason
	if d.seen[key] {
		return
	}
	d.seen[key] = true
	d.items = append(d.items, Degradation{Scope: scope, Status: status, Reason: reason})
}

func (d *degradationList) list() []Degradation {
	if len(d.items) == 0 {
		return nil
	}
	out := make([]Degradation, len(d.items))
	copy(out, d.items)
	return out
}

// rowView provides case-insensitive, whitelisted-column access to one row.
type rowView struct {
	index map[string]int
	row   []string
}

func newRowView(columns, row []string) rowView {
	index := make(map[string]int, len(columns))
	for i, column := range columns {
		name := strings.ToLower(strings.TrimSpace(column))
		if name == "" {
			continue
		}
		if _, exists := index[name]; !exists {
			index[name] = i
		}
	}
	return rowView{index: index, row: row}
}

func (v rowView) has(names ...string) bool {
	for _, name := range names {
		if _, ok := v.index[name]; ok {
			return true
		}
	}
	return false
}

func (v rowView) cell(names ...string) string {
	for _, name := range names {
		if i, ok := v.index[name]; ok {
			if i >= 0 && i < len(v.row) {
				return v.row[i]
			}
			return ""
		}
	}
	return ""
}

// cleanCell trims a cell and treats the mysql batch NULL marker as absent.
func cleanCell(value string) string {
	trimmed := strings.TrimSpace(value)
	if strings.EqualFold(trimmed, "NULL") {
		return ""
	}
	return trimmed
}

// extractKV parses SHOW-style two-column results (Variable_name, Value).
func extractKV(obs Observation) (map[string]string, bool) {
	if len(obs.Columns) == 0 {
		return nil, false
	}
	nameIndex, valueIndex := -1, -1
	for i, column := range obs.Columns {
		switch strings.ToLower(strings.TrimSpace(column)) {
		case "variable_name":
			if nameIndex < 0 {
				nameIndex = i
			}
		case "value":
			if valueIndex < 0 {
				valueIndex = i
			}
		}
	}
	if nameIndex < 0 || valueIndex < 0 {
		return nil, false
	}
	values := make(map[string]string)
	for _, row := range obs.Rows {
		if nameIndex >= len(row) || valueIndex >= len(row) {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(row[nameIndex]))
		if name == "" {
			continue
		}
		if _, exists := values[name]; !exists {
			values[name] = row[valueIndex]
		}
	}
	return values, true
}

// sanitizeAllowed keeps only short, explicitly allowed token characters so no
// arbitrary text (passwords, DSNs, raw rows) can leak into output strings.
func sanitizeAllowed(value string, maxRunes int, extra string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", false
	}
	count := 0
	for _, r := range trimmed {
		allowed := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune(extra, r)
		if !allowed {
			return "", false
		}
		count++
		if count > maxRunes {
			return "", false
		}
	}
	return trimmed, true
}

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// validUUID accepts only a non-zero canonical UUID and returns it lower-cased.
func validUUID(value string) (string, bool) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" || trimmed == "00000000-0000-0000-0000-000000000000" {
		return "", false
	}
	if !uuidRE.MatchString(trimmed) {
		return "", false
	}
	return trimmed, true
}

// sanitizeGTID keeps only GTID-set characters (UUIDs, intervals, separators)
// and collapses whitespace to single spaces.
func sanitizeGTID(value string, maxRunes int) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", true
	}
	var builder strings.Builder
	count := 0
	pendingSpace := false
	for _, r := range trimmed {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if builder.Len() > 0 {
				pendingSpace = true
			}
			continue
		}
		hex := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
		if !hex && r != ':' && r != ',' && r != '-' {
			return "", false
		}
		if pendingSpace {
			builder.WriteByte(' ')
			count++
			pendingSpace = false
		}
		if r >= 'A' && r <= 'F' {
			r = r - 'A' + 'a'
		}
		builder.WriteRune(r)
		count++
		if count > maxRunes {
			return "", false
		}
	}
	return builder.String(), true
}

func parseBoolCell(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "on", "yes", "true":
		return true, true
	case "0", "off", "no", "false":
		return false, true
	default:
		return false, false
	}
}

func parseUint64Cell(value string) (uint64, bool) {
	trimmed := cleanCell(value)
	if trimmed == "" {
		return 0, false
	}
	parsed, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func parseUint32Cell(value string) (uint32, bool) {
	trimmed := cleanCell(value)
	if trimmed == "" {
		return 0, false
	}
	parsed, err := strconv.ParseUint(trimmed, 10, 32)
	if err != nil {
		return 0, false
	}
	return uint32(parsed), true
}

func parseInt64Cell(value string) (int64, bool) {
	trimmed := cleanCell(value)
	if trimmed == "" {
		return 0, false
	}
	parsed, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func parseIntCell(value string) (int, bool) {
	parsed, ok := parseInt64Cell(value)
	if !ok || parsed < 0 || parsed > int64(^uint(0)>>1) {
		return 0, false
	}
	return int(parsed), true
}

func normalizeThreadState(value string) string {
	switch strings.ToLower(cleanCell(value)) {
	case "":
		return ""
	case "yes":
		return "yes"
	case "no":
		return "no"
	case "connecting":
		return "connecting"
	default:
		return "unknown"
	}
}

func boolPointer(value bool) *bool {
	copy := value
	return &copy
}

func uint32Pointer(value uint32) *uint32 {
	copy := value
	return &copy
}

func uint64Pointer(value uint64) *uint64 {
	copy := value
	return &copy
}

func int64Pointer(value int64) *int64 {
	copy := value
	return &copy
}
