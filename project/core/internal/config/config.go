// Package config merges settings with one fixed precedence:
// command line > environment > file > defaults.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
)

// Settings are the resolved runtime configuration.
type Settings struct {
	Addr        string
	WebDir      string
	DBPath      string
	SchemaPath  string
	TreeRoot    string
	LogDir      string
	AuthMode    string
	WriteGroups string
}

// Defaults returns the built-in values used when nothing else is set.
func Defaults() Settings {
	return Settings{
		Addr:        ":8080",
		WebDir:      "core/frontend/dist",
		DBPath:      "data/ops-platform.db",
		SchemaPath:  "core/internal/store/schema/001_init.sql",
		TreeRoot:    ".",
		LogDir:      "data/logs",
		AuthMode:    "proxy",
		WriteGroups: "ops-write,ops-admin",
	}
}

type fileShape struct {
	Addr        string `json:"addr"`
	WebDir      string `json:"web_dir"`
	DBPath      string `json:"db"`
	SchemaPath  string `json:"schema"`
	TreeRoot    string `json:"tree"`
	LogDir      string `json:"log_dir"`
	AuthMode    string `json:"auth"`
	WriteGroups string `json:"write_groups"`
}

// Load resolves settings. Missing files are ignored; malformed files fail.
func Load(path string, flags map[string]string, getenv func(string) string) (Settings, error) {
	settings := Defaults()
	if path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				return settings, err
			}
		} else {
			var file fileShape
			if err := json.Unmarshal(raw, &file); err != nil {
				return settings, err
			}
			apply(&settings, file.Addr, file.WebDir, file.DBPath, file.SchemaPath, file.TreeRoot, file.LogDir, file.AuthMode, file.WriteGroups)
		}
	}
	if getenv != nil {
		apply(&settings, getenv("OPS_ADDR"), getenv("OPS_WEB_DIR"), getenv("OPS_DB"), getenv("OPS_SCHEMA"),
			getenv("OPS_TREE"), getenv("OPS_LOG_DIR"), getenv("OPS_AUTH"), getenv("OPS_WRITE_GROUPS"))
	}
	apply(&settings, flags["addr"], flags["web"], flags["db"], flags["schema"], flags["tree"], flags["log-dir"], flags["auth"], flags["auth-write-groups"])
	return settings, nil
}

func apply(settings *Settings, addr, web, db, schema, tree, logDir, auth, groups string) {
	set(&settings.Addr, addr)
	set(&settings.WebDir, web)
	set(&settings.DBPath, db)
	set(&settings.SchemaPath, schema)
	set(&settings.TreeRoot, tree)
	set(&settings.LogDir, logDir)
	set(&settings.AuthMode, auth)
	set(&settings.WriteGroups, groups)
}

func set(target *string, value string) {
	if strings.TrimSpace(value) != "" {
		*target = value
	}
}
