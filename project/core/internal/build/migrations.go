package build

import (
	"path/filepath"
	"sort"
)

// MigrationFiles lists module migrations in registration order.
func (p *Plan) MigrationFiles() []string {
	files := make([]string, 0)
	for _, id := range p.Order {
		module, ok := p.Modules[id]
		if !ok {
			continue
		}
		matches, err := filepath.Glob(filepath.Join(module.dir, "db", "migrations", "*.sql"))
		if err != nil {
			continue
		}
		sort.Strings(matches)
		files = append(files, matches...)
	}
	return files
}
