package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/build"
	"ops-platform/platform/core/internal/store"
)

const handoverSchemaVersion = "1.0"

type handoverManifest struct {
	SchemaVersion   string         `json:"schema_version"`
	GeneratedAt     time.Time      `json:"generated_at"`
	PlatformVersion string         `json:"platform_version"`
	Project         string         `json:"project,omitempty"`
	Counts          handoverCounts `json:"counts"`
	Files           []handoverFile `json:"files"`
}

type handoverCounts struct {
	Objects   int `json:"objects"`
	Relations int `json:"relations"`
	Artifacts int `json:"artifacts"`
}

type handoverFile struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type handoverArtifact struct {
	ID          string    `json:"id"`
	ExecutionID string    `json:"execution_id"`
	NodeID      string    `json:"node_id,omitempty"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name,omitempty"`
	SHA256      string    `json:"sha256,omitempty"`
	Bytes       int64     `json:"bytes"`
	CreatedAt   time.Time `json:"created_at"`
	PackagePath string    `json:"package_path,omitempty"`
	Stored      bool      `json:"stored"`
}

func runHandover(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ops-platform handover <export|verify> [flags]")
		os.Exit(2)
	}
	switch args[0] {
	case "export":
		runHandoverExport(args[1:])
	case "verify":
		runHandoverVerify(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "handover: unknown action %q\n", args[0])
		os.Exit(2)
	}
}

func runHandoverExport(args []string) {
	flags := flag.NewFlagSet("handover export", flag.ExitOnError)
	dbPath := flags.String("db", "data/ops-platform.db", "SQLite database path")
	schemaPath := flags.String("schema", "core/internal/store/schema/001_init.sql", "SQLite schema path")
	out := flags.String("out", "handover.zip", "handover package path")
	project := flags.String("project", "", "optional project asset id")
	_ = flags.Parse(args)

	ctx := context.Background()
	sqlStore, err := store.NewSQLite(*dbPath)
	if err != nil {
		fatal("handover export: open sqlite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(ctx, *schemaPath); err != nil {
		fatal("handover export: migrate: %v", err)
	}

	assets, err := sqlStore.ListAssets(ctx, "")
	if err != nil {
		fatal("handover export: list assets: %v", err)
	}
	assets, include := filterHandoverAssets(assets, *project)
	relations, err := collectHandoverRelations(ctx, sqlStore, include)
	if err != nil {
		fatal("handover export: list relations: %v", err)
	}
	artifacts, artifactFiles, err := collectHandoverArtifacts(ctx, sqlStore)
	if err != nil {
		fatal("handover export: list artifacts: %v", err)
	}

	for index := range assets {
		assets[index] = sanitizeHandoverAsset(assets[index])
	}
	objectsJSON, _ := json.MarshalIndent(assets, "", "  ")
	relationsJSON, _ := json.MarshalIndent(relations, "", "  ")
	artifactsJSON, _ := json.MarshalIndent(artifacts, "", "  ")
	platformVersion, _ := build.PlatformVersion(".")
	manifest := handoverManifest{
		SchemaVersion:   handoverSchemaVersion,
		GeneratedAt:     time.Now().UTC(),
		PlatformVersion: platformVersion,
		Project:         *project,
		Counts:          handoverCounts{Objects: len(assets), Relations: len(relations), Artifacts: len(artifacts)},
	}

	if dir := filepath.Dir(*out); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fatal("handover export: mkdir: %v", err)
		}
	}
	file, err := os.Create(*out)
	if err != nil {
		fatal("handover export: create: %v", err)
	}
	writer := zip.NewWriter(file)
	files := make([]handoverFile, 0)
	for _, item := range []struct {
		name string
		data []byte
	}{
		{"objects.json", objectsJSON},
		{"relations.json", relationsJSON},
		{"artifacts.json", artifactsJSON},
	} {
		written, writeErr := writeHandoverFile(writer, item.name, item.data)
		if writeErr != nil {
			_ = writer.Close()
			_ = file.Close()
			fatal("handover export: write %s: %v", item.name, writeErr)
		}
		files = append(files, written)
	}
	for _, artifact := range artifacts {
		if !artifact.Stored {
			continue
		}
		data := artifactFiles[artifact.ID]
		written, writeErr := writeHandoverFile(writer, artifact.PackagePath, data)
		if writeErr != nil {
			_ = writer.Close()
			_ = file.Close()
			fatal("handover export: write artifact %s: %v", artifact.ID, writeErr)
		}
		files = append(files, written)
	}
	manifest.Files = files
	manifestJSON, _ := json.MarshalIndent(manifest, "", "  ")
	if _, err := writeHandoverFile(writer, "handover.json", manifestJSON); err != nil {
		_ = writer.Close()
		_ = file.Close()
		fatal("handover export: write manifest: %v", err)
	}
	if err := writer.Close(); err != nil {
		_ = file.Close()
		fatal("handover export: close zip: %v", err)
	}
	if err := file.Close(); err != nil {
		fatal("handover export: close file: %v", err)
	}
	detail, _ := json.Marshal(map[string]any{"out": *out, "counts": manifest.Counts})
	_ = sqlStore.RecordAudit(ctx, store.AuditEntry{
		Actor:  "cli",
		Action: "handover.export",
		Detail: string(detail),
		At:     time.Now().UTC(),
	})
	fmt.Printf("handover export ok out=%s objects=%d relations=%d artifacts=%d\n", *out, len(assets), len(relations), len(artifacts))
}

func runHandoverVerify(args []string) {
	flags := flag.NewFlagSet("handover verify", flag.ExitOnError)
	input := flags.String("in", "handover.zip", "handover package path")
	_ = flags.Parse(args)

	files, err := readHandoverZip(*input)
	if err != nil {
		fatal("handover verify: %v", err)
	}
	manifestRaw, ok := files["handover.json"]
	if !ok {
		fatal("handover verify: handover.json is missing")
	}
	var manifest handoverManifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		fatal("handover verify: decode manifest: %v", err)
	}
	if manifest.SchemaVersion != handoverSchemaVersion {
		fatal("handover verify: unsupported schema_version %q", manifest.SchemaVersion)
	}
	for _, file := range manifest.Files {
		data, ok := files[file.Name]
		if !ok {
			fatal("handover verify: missing file %q", file.Name)
		}
		hash := sha256.Sum256(data)
		if hex.EncodeToString(hash[:]) != file.SHA256 || int64(len(data)) != file.Bytes {
			fatal("handover verify: checksum mismatch for %q", file.Name)
		}
	}
	var objects []storage.Asset
	if err := json.Unmarshal(files["objects.json"], &objects); err != nil {
		fatal("handover verify: decode objects: %v", err)
	}
	var relations []storage.Association
	if err := json.Unmarshal(files["relations.json"], &relations); err != nil {
		fatal("handover verify: decode relations: %v", err)
	}
	var artifacts []handoverArtifact
	if err := json.Unmarshal(files["artifacts.json"], &artifacts); err != nil {
		fatal("handover verify: decode artifacts: %v", err)
	}
	if len(objects) != manifest.Counts.Objects || len(relations) != manifest.Counts.Relations || len(artifacts) != manifest.Counts.Artifacts {
		fatal("handover verify: counts do not match manifest")
	}
	clean := store.NewMemoryStore()
	ctx := context.Background()
	objectTypes := map[string]bool{}
	for _, object := range objects {
		if !objectTypes[object.ObjectType] {
			objectTypes[object.ObjectType] = true
			if err := clean.UpsertObjectType(ctx, storage.ObjectType{
				Name:        object.ObjectType,
				DisplayName: object.ObjectType,
				Source:      "handover",
				CreatedAt:   time.Now().UTC(),
			}); err != nil {
				fatal("handover verify: import object type %s: %v", object.ObjectType, err)
			}
		}
		if err := clean.UpsertAsset(ctx, object); err != nil {
			fatal("handover verify: import object %s: %v", object.ID, err)
		}
	}
	for _, relation := range relations {
		if err := clean.UpsertAssociation(ctx, relation); err != nil {
			fatal("handover verify: import relation %s: %v", relation.ID, err)
		}
	}
	fmt.Printf("handover verify ok objects=%d relations=%d artifacts=%d\n", len(objects), len(relations), len(artifacts))
}

func filterHandoverAssets(assets []storage.Asset, project string) ([]storage.Asset, map[string]bool) {
	include := make(map[string]bool, len(assets))
	if project == "" {
		for _, asset := range assets {
			include[asset.ID] = true
		}
		return assets, include
	}
	include[project] = true
	for _, asset := range assets {
		if asset.Labels["project"] == project || asset.ID == project {
			include[asset.ID] = true
		}
	}
	out := make([]storage.Asset, 0, len(include))
	for _, asset := range assets {
		if include[asset.ID] {
			out = append(out, asset)
		}
	}
	return out, include
}

func collectHandoverRelations(ctx context.Context, sqlStore *store.SQLiteStore, include map[string]bool) ([]storage.Association, error) {
	seen := map[string]bool{}
	out := make([]storage.Association, 0)
	assets, err := sqlStore.ListAssets(ctx, "")
	if err != nil {
		return nil, err
	}
	for _, asset := range assets {
		if !include[asset.ID] {
			continue
		}
		relations, err := sqlStore.ListAssociations(ctx, asset.ID)
		if err != nil {
			return nil, err
		}
		for _, relation := range relations {
			if seen[relation.ID] || !include[relation.SourceID] || !include[relation.TargetID] {
				continue
			}
			seen[relation.ID] = true
			out = append(out, relation)
		}
	}
	return out, nil
}

func collectHandoverArtifacts(ctx context.Context, sqlStore *store.SQLiteStore) ([]handoverArtifact, map[string][]byte, error) {
	executions, err := sqlStore.ListExecutions(ctx, 100)
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	out := make([]handoverArtifact, 0)
	files := map[string][]byte{}
	for _, execution := range executions {
		artifacts, err := sqlStore.ListArtifactsByExecution(ctx, execution.ID)
		if err != nil {
			return nil, nil, err
		}
		for _, artifact := range artifacts {
			if seen[artifact.ID] {
				continue
			}
			seen[artifact.ID] = true
			item := handoverArtifact{
				ID: artifact.ID, ExecutionID: artifact.ExecutionID, NodeID: artifact.NodeID,
				Kind: artifact.Kind, Name: artifact.Name, SHA256: artifact.SHA256,
				Bytes: artifact.Bytes, CreatedAt: artifact.CreatedAt,
			}
			if data, readErr := os.ReadFile(artifact.Path); readErr == nil {
				item.Stored = true
				item.PackagePath = "artifacts/" + artifact.ID
				files[artifact.ID] = data
			}
			out = append(out, item)
		}
	}
	return out, files, nil
}

func writeHandoverFile(writer *zip.Writer, name string, data []byte) (handoverFile, error) {
	header := &zip.FileHeader{Name: name, Method: zip.Deflate}
	header.SetMode(0o644)
	target, err := writer.CreateHeader(header)
	if err != nil {
		return handoverFile{}, err
	}
	if _, err := io.Copy(target, bytes.NewReader(data)); err != nil {
		return handoverFile{}, err
	}
	hash := sha256.Sum256(data)
	return handoverFile{Name: name, SHA256: hex.EncodeToString(hash[:]), Bytes: int64(len(data))}, nil
}

func readHandoverZip(path string) (map[string][]byte, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	files := map[string][]byte{}
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		handle, err := file.Open()
		if err != nil {
			return nil, err
		}
		data, readErr := io.ReadAll(handle)
		_ = handle.Close()
		if readErr != nil {
			return nil, readErr
		}
		files[file.Name] = data
	}
	return files, nil
}

func sanitizeHandoverAsset(asset storage.Asset) storage.Asset {
	if len(asset.Labels) == 0 {
		return asset
	}
	clean := make(map[string]string, len(asset.Labels))
	for key, value := range asset.Labels {
		if sensitiveHandoverKey(key) {
			continue
		}
		clean[key] = value
	}
	asset.Labels = clean
	return asset
}

func sensitiveHandoverKey(key string) bool {
	lower := strings.ToLower(key)
	for _, marker := range []string{"password", "passwd", "secret", "token", "credential", "private_key", "access_key", "api_key"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
