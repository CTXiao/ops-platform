// Package commands holds the declarative, read-only CLI query catalog for the
// net module. It is data only: the module never opens a network connection or
// executes a command from this package.
package commands

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed queries.json
var queriesJSON []byte

// SpecVersion is the only accepted catalog envelope version.
const SpecVersion = "net-queries/v1"

// QueryDef is one static, read-only query command.
type QueryDef struct {
	Command string `json:"command"`
}

// Dialect is one vendor CLI dialect and its per-family query definitions.
type Dialect struct {
	Dialect string                `json:"dialect"`
	Queries map[string][]QueryDef `json:"queries"`
}

// Catalog is the complete declarative query table for the net module.
type Catalog struct {
	Spec     string             `json:"spec"`
	Families []string           `json:"families"`
	Dialects map[string]Dialect `json:"dialects"`
}

// Raw returns a copy of the embedded declarative catalog bytes.
func Raw() []byte { return append([]byte(nil), queriesJSON...) }

// Load decodes and validates the embedded catalog.
func Load() (Catalog, error) {
	decoder := json.NewDecoder(bytes.NewReader(queriesJSON))
	decoder.DisallowUnknownFields()
	var catalog Catalog
	if err := decoder.Decode(&catalog); err != nil {
		return Catalog{}, fmt.Errorf("net queries: %w", err)
	}
	if catalog.Spec != SpecVersion {
		return Catalog{}, fmt.Errorf("net queries: spec must be %s, got %q", SpecVersion, catalog.Spec)
	}
	if len(catalog.Families) == 0 {
		return Catalog{}, fmt.Errorf("net queries: families is empty")
	}
	families := map[string]bool{}
	for _, family := range catalog.Families {
		if strings.TrimSpace(family) == "" || families[family] {
			return Catalog{}, fmt.Errorf("net queries: invalid or duplicate family %q", family)
		}
		families[family] = true
	}
	if len(catalog.Dialects) == 0 {
		return Catalog{}, fmt.Errorf("net queries: dialects is empty")
	}
	for vendor, dialect := range catalog.Dialects {
		if strings.TrimSpace(dialect.Dialect) == "" {
			return Catalog{}, fmt.Errorf("net queries: %s dialect is empty", vendor)
		}
		for family := range dialect.Queries {
			if !families[family] {
				return Catalog{}, fmt.Errorf("net queries: %s declares unknown family %q", vendor, family)
			}
		}
		for _, family := range catalog.Families {
			defs := dialect.Queries[family]
			if len(defs) == 0 {
				return Catalog{}, fmt.Errorf("net queries: %s lacks family %q", vendor, family)
			}
			seen := map[string]bool{}
			for _, def := range defs {
				if strings.TrimSpace(def.Command) == "" {
					return Catalog{}, fmt.Errorf("net queries: %s/%s has empty command", vendor, family)
				}
				canonical := strings.Join(strings.Fields(strings.ToLower(def.Command)), " ")
				if canonical != def.Command {
					return Catalog{}, fmt.Errorf("net queries: %s/%s command %q is not canonical", vendor, family, def.Command)
				}
				if seen[canonical] {
					return Catalog{}, fmt.Errorf("net queries: %s/%s repeats %q", vendor, family, canonical)
				}
				seen[canonical] = true
			}
		}
	}
	return catalog, nil
}

// MustLoad returns the embedded catalog or panics when it is invalid.
func MustLoad() Catalog {
	catalog, err := Load()
	if err != nil {
		panic(err)
	}
	return catalog
}
