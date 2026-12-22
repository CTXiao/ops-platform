package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// PlatformVersion reads platform.json at the tree root.
func PlatformVersion(root string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, "platform.json"))
	if err != nil {
		return "", err
	}
	var document struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return "", err
	}
	if strings.TrimSpace(document.Version) == "" {
		return "", fmt.Errorf("platform.json version is empty")
	}
	return document.Version, nil
}

// Satisfies reports whether version meets a simple constraint: >=, >, <=, <, or exact.
func Satisfies(version, constraint string) bool {
	constraint = strings.TrimSpace(constraint)
	if constraint == "" {
		return true
	}
	for _, prefix := range []string{">=", "<=", ">", "<", "="} {
		if strings.HasPrefix(constraint, prefix) {
			return compare(version, strings.TrimSpace(constraint[len(prefix):]), prefix)
		}
	}
	return compare(version, constraint, "=")
}

func compare(left, right, operator string) bool {
	cmp, ok := semverCompare(left, right)
	if !ok {
		return false
	}
	switch operator {
	case ">=":
		return cmp >= 0
	case "<=":
		return cmp <= 0
	case ">":
		return cmp > 0
	case "<":
		return cmp < 0
	default:
		return cmp == 0
	}
}

func semverCompare(left, right string) (int, bool) {
	leftParts, ok := parseVersion(left)
	if !ok {
		return 0, false
	}
	rightParts, ok := parseVersion(right)
	if !ok {
		return 0, false
	}
	for index := 0; index < 3; index++ {
		if leftParts[index] < rightParts[index] {
			return -1, true
		}
		if leftParts[index] > rightParts[index] {
			return 1, true
		}
	}
	return 0, true
}

func parseVersion(value string) ([3]int, bool) {
	var parts [3]int
	trimmed := strings.TrimPrefix(strings.TrimSpace(value), "v")
	if index := strings.IndexAny(trimmed, "-+"); index >= 0 {
		trimmed = trimmed[:index]
	}
	segments := strings.Split(trimmed, ".")
	if len(segments) != 3 {
		return parts, false
	}
	for index, segment := range segments {
		number, err := strconv.Atoi(segment)
		if err != nil {
			return parts, false
		}
		parts[index] = number
	}
	return parts, true
}
