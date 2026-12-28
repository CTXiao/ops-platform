package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"ops-platform/platform/core/api"
	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	landingapi "ops-platform/platform/core/api/landing"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/build"
	capabilities "ops-platform/platform/core/internal/capabilities"
	"ops-platform/platform/core/internal/config"
	"ops-platform/platform/core/internal/launcher"
	"ops-platform/platform/core/internal/logging"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

// moduleDirs resolves a module ID to its directory so recipes load from the
// tree and never from the binary.
type moduleDirs struct {
	root string
	tree *registry.Registry
}

// artifactStore is the durable artifact surface used by the API adapter.
type artifactStore interface {
	SaveArtifact(ctx context.Context, artifact store.Artifact) error
	ListArtifactsByExecution(ctx context.Context, executionID string) ([]store.Artifact, error)
	GetArtifact(ctx context.Context, id string) (*store.Artifact, error)
}

type artifactAdapter struct{ inner artifactStore }

// executionStore is the durable execution listing surface.
type executionStore interface {
	ListExecutions(ctx context.Context, limit int) ([]*runtime.Execution, error)
}

type executionAdapter struct{ inner executionStore }

func (a executionAdapter) ListProjectExecutions(ctx context.Context, projectID string, limit int) ([]runtime.Execution, error) {
	items, err := a.inner.(interface {
		ListProjectExecutions(context.Context, string, int) ([]*runtime.Execution, error)
	}).ListProjectExecutions(ctx, projectID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]runtime.Execution, 0, len(items))
	for _, item := range items {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out, nil
}

func (a executionAdapter) ListExecutions(ctx context.Context, limit int) ([]runtime.Execution, error) {
	items, err := a.inner.ListExecutions(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]runtime.Execution, 0, len(items))
	for _, item := range items {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out, nil
}

func (a artifactAdapter) ListArtifactsByExecution(ctx context.Context, executionID string) ([]api.ArtifactInfo, error) {
	items, err := a.inner.ListArtifactsByExecution(ctx, executionID)
	if err != nil {
		return nil, err
	}
	out := make([]api.ArtifactInfo, 0, len(items))
	for _, item := range items {
		out = append(out, api.ArtifactInfo{
			ID: item.ID, ExecutionID: item.ExecutionID, NodeID: item.NodeID,
			Kind: item.Kind, Name: item.Name, SHA256: item.SHA256,
			Bytes: item.Bytes, CreatedAt: item.CreatedAt, Path: item.Path,
		})
	}
	return out, nil
}

func (a artifactAdapter) GetArtifact(ctx context.Context, id string) (*api.ArtifactInfo, error) {
	item, err := a.inner.GetArtifact(ctx, id)
	if errors.Is(err, store.ErrArtifactNotFound) {
		return nil, api.ErrArtifactNotFound
	}
	if err != nil {
		return nil, err
	}
	return &api.ArtifactInfo{
		ID: item.ID, ExecutionID: item.ExecutionID, NodeID: item.NodeID,
		Kind: item.Kind, Name: item.Name, SHA256: item.SHA256,
		Bytes: item.Bytes, CreatedAt: item.CreatedAt, Path: item.Path,
	}, nil
}

func (m moduleDirs) Dir(moduleID string) (string, error) {
	for _, node := range m.tree.Nodes {
		if node.ID == moduleID {
			return filepath.Join(m.root, node.Path), nil
		}
	}
	return "", fmt.Errorf("module %s is not in the tree", moduleID)
}

// syncObjectTypes makes the manifest the only source of object types: every
// declared type exists in the registry table before any capability runs.
func syncObjectTypes(objectStore storage.Store, tree *registry.Registry) error {
	now := time.Now().UTC()
	for _, node := range tree.Nodes {
		for _, objectType := range node.ObjectTypes {
			if err := objectStore.UpsertObjectType(context.Background(), storage.ObjectType{
				Name:        objectType.Name,
				DisplayName: objectType.DisplayName,
				ModuleID:    node.ID,
				Source:      "manifest",
				CreatedAt:   now,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// declaredEdges flattens manifest relations for association write validation.
func declaredEdges(tree *registry.Registry) []store.Edge {
	edges := make([]store.Edge, 0)
	for _, node := range tree.Nodes {
		for _, relation := range node.Relations {
			edges = append(edges, store.Edge{
				SourceType: relation.SourceType,
				TargetType: relation.TargetType,
				Semantics:  relation.Semantics,
				Scenario:   relation.Scenario,
				Order:      relation.Order,
			})
		}
	}
	return edges
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "build":
			runBuild(os.Args[2:])
			return
		case "serve":
			runServe(os.Args[2:])
			return
		case "maintain":
			runMaintain(os.Args[2:])
			return
		case "handover":
			runHandover(os.Args[2:])
			return
		case "access-init":
			runAccessInit(os.Args[2:])
			return
		}
	}
	runServe(os.Args[1:])
}

// runAccessInit explicitly creates the independent target-credential master key.
func runAccessInit(args []string) {
	flags := flag.NewFlagSet("access-init", flag.ExitOnError)
	keyPath := flags.String("key", "conf/access-master.key", "path for the independent 0600 master key")
	_ = flags.Parse(args)
	if err := secretbox.CreateKeyFile(*keyPath); err != nil {
		log.Fatalf("access-init: %v", err)
	}
	log.Printf("access master key created at %s; back it up separately and never commit it", *keyPath)
}

// runMaintain prunes old artifacts whose executions finished successfully.
func runMaintain(args []string) {
	flags := flag.NewFlagSet("maintain", flag.ExitOnError)
	dbPath := flags.String("db", "data/ops-platform.db", "SQLite database path")
	retention := flags.Duration("retention", 720*time.Hour, "artifact retention window")
	dryRun := flags.Bool("dry-run", false, "report without deleting")
	if err := flags.Parse(args); err != nil {
		log.Fatalf("maintain: %v", err)
	}
	sqlStore, err := store.NewSQLite(*dbPath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	cutoff := time.Now().UTC().Add(-*retention)
	artifacts, err := sqlStore.ListPrunableArtifacts(context.Background(), cutoff)
	if err != nil {
		log.Fatalf("list artifacts: %v", err)
	}
	removed := 0
	for _, artifact := range artifacts {
		if *dryRun {
			log.Printf("would remove %s %s", artifact.ID, artifact.Path)
			continue
		}
		if err := os.Remove(artifact.Path); err != nil && !os.IsNotExist(err) {
			log.Printf("skip %s: %v", artifact.ID, err)
			continue
		}
		if err := sqlStore.DeleteArtifact(context.Background(), artifact.ID); err != nil {
			log.Printf("skip %s: %v", artifact.ID, err)
			continue
		}
		removed++
	}
	log.Printf("artifacts pruned=%d cutoff=%s dry_run=%t", removed, cutoff.Format(time.RFC3339), *dryRun)
}

func runBuild(args []string) {
	flags := flag.NewFlagSet("build", flag.ExitOnError)
	treeRoot := flags.String("tree", ".", "path to platform tree root")
	out := flags.String("out", "dist/start.json", "path to write start manifest")
	platform := flags.String("platform", "1.0.0", "platform version for depends_on.platform checks")
	enable := flags.String("enable", "", "comma separated module ids; empty = all")
	packaged := flags.Bool("packaged", false, "scan a single-directory product (compiled entries may be absent)")
	_ = flags.Parse(args)

	scan := build.Scan
	if *packaged {
		scan = build.ScanPackaged
	}
	plan, err := scan(*treeRoot)
	if err != nil {
		log.Fatalf("scan tree: %v", err)
	}
	manifest, err := build.NewStartManifestFor(plan, *platform, splitList(*enable))
	if err != nil {
		log.Fatalf("build start manifest: %v", err)
	}
	if err := build.WriteStartManifest(*out, manifest); err != nil {
		log.Fatalf("write start manifest: %v", err)
	}
	log.Printf("start manifest written out=%s modules=%d order=%d capabilities=%d", *out, len(manifest.Modules), len(manifest.RegistrationOrder), len(manifest.Capabilities))
}

func runServe(args []string) {
	flags := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := flags.String("addr", ":8080", "HTTP listen address")
	treeRoot := flags.String("tree", ".", "path to platform tree root")
	webDir := flags.String("web", "core/frontend/dist", "path to built frontend")
	dbPath := flags.String("db", "data/ops-platform.db", "SQLite database path; empty = memory store")
	schemaPath := flags.String("schema", "core/internal/store/schema/001_init.sql", "SQLite schema path")
	artifactsDir := flags.String("artifacts-dir", "data/artifacts", "directory for raw action output")
	authMode := flags.String("auth", "proxy", "authorization mode: proxy (reverse-proxy headers) or off (local dev only)")
	userHeader := flags.String("auth-user-header", api.DefaultUserHeader, "identity header injected by the reverse proxy")
	groupsHeader := flags.String("auth-groups-header", api.DefaultGroupsHeader, "group header injected by the reverse proxy")
	writeGroups := flags.String("auth-write-groups", "ops-write,ops-admin", "comma separated groups allowed to call non-safe methods")
	logDir := flags.String("log-dir", "data/logs", "directory for JSON line logs; empty disables the file log")
	startPath := flags.String("start", "", "optional start manifest to validate before serving")
	packaged := flags.Bool("packaged", false, "validate the start manifest against a packaged tree")
	_ = flags.Parse(args)

	flagValues := map[string]string{}
	flags.Visit(func(current *flag.Flag) { flagValues[current.Name] = current.Value.String() })
	settings, configErr := config.Load("conf/config.json", flagValues, os.Getenv)
	if configErr != nil {
		log.Fatalf("load config: %v", configErr)
	}
	*addr = settings.Addr
	*webDir = settings.WebDir
	*dbPath = settings.DBPath
	*schemaPath = settings.SchemaPath
	*treeRoot = settings.TreeRoot
	*logDir = settings.LogDir
	*authMode = settings.AuthMode
	*writeGroups = settings.WriteGroups

	if *authMode != "proxy" && *authMode != "off" {
		log.Fatalf("auth mode must be proxy or off, got %q", *authMode)
	}
	var startEnabled map[string]bool
	if *startPath != "" {
		load := launcher.Load
		if *packaged {
			load = launcher.LoadPackaged
		}
		result, err := load(*startPath, *treeRoot)
		if err != nil {
			log.Fatalf("validate start manifest: %v", err)
		}
		startEnabled = result.Enabled
		log.Printf("start manifest ok modules=%d capabilities=%d", len(result.Enabled), len(result.Manifest.Capabilities))
	}

	tree, err := registry.Load(*treeRoot)
	if err != nil {
		log.Fatalf("load tree: %v", err)
	}
	scanTree := build.Scan
	if *packaged {
		scanTree = build.ScanPackaged
	}
	plan, planErr := scanTree(*treeRoot)
	if planErr != nil {
		log.Fatalf("scan tree: %v", planErr)
	}

	var (
		engine        *runtime.Engine
		sink          store.AuditSink
		objectStore   storage.Store
		accessRepo    accessapi.Repository
		transferStore api.TransferStore
	)
	if *dbPath == "" {
		memory := store.NewMemoryStore()
		sink = memory
		objectStore = memory
		accessRepo = memory
		transferStore = memory
		engine = runtime.NewEngine(memory)
	} else {
		sqlStore, storeErr := store.NewSQLite(*dbPath)
		if storeErr != nil {
			log.Fatalf("open sqlite: %v", storeErr)
		}
		defer func() { _ = sqlStore.Close() }()
		if migrateErr := sqlStore.Migrate(context.Background(), *schemaPath); migrateErr != nil {
			log.Fatalf("migrate sqlite: %v", migrateErr)
		}
		if files := plan.MigrationFiles(); len(files) > 0 {
			if migrateErr := sqlStore.MigrateFiles(context.Background(), files); migrateErr != nil {
				log.Fatalf("apply module migrations: %v", migrateErr)
			}
		}
		sink = sqlStore
		objectStore = sqlStore
		accessRepo = sqlStore
		transferStore = sqlStore
		engine = runtime.NewEngine(sqlStore)
	}
	keyPath := strings.TrimSpace(os.Getenv("OPS_ACCESS_KEY_FILE"))
	if keyPath == "" {
		keyPath = "conf/access-master.key"
	}
	box, boxErr := secretbox.Load(keyPath, os.Getenv)
	if boxErr != nil {
		log.Fatalf("load access master key: %v", boxErr)
	}
	accessService := accessapi.NewService(accessRepo, box)
	accessService.VerificationAuthorizer = api.NewAccessVerificationAuthorizer(engine, tree)

	caps := capabilities.New()
	enabledModules := make(map[string]bool, len(tree.Nodes))
	if startEnabled != nil {
		enabledModules = startEnabled
	} else {
		for _, node := range tree.Nodes {
			enabledModules[node.ID] = true
		}
	}
	if syncErr := syncObjectTypes(objectStore, tree); syncErr != nil {
		log.Fatalf("sync object types: %v", syncErr)
	}
	objectStore = store.NewValidated(objectStore, declaredEdges(tree))
	if logSink, ok := sink.(logging.Sink); ok {
		objectStore = store.NewTimeline(objectStore, logSink)
	}
	var artifacts capapi.ArtifactSink
	var artifactReader api.ArtifactReader
	var executionReader api.ExecutionReader
	if saver, ok := sink.(artifactStore); ok {
		artifacts = &store.ArtifactWriter{Root: *artifactsDir, Store: saver}
		artifactReader = artifactAdapter{inner: saver}
	}
	if lister, ok := sink.(executionStore); ok {
		executionReader = executionAdapter{inner: lister}
	}
	if registerErr := launcher.RegisterEnabled(capapi.Deps{Storage: objectStore, Modules: moduleDirs{root: *treeRoot, tree: tree}, Artifacts: artifacts}, enabledModules, caps); registerErr != nil {
		log.Fatalf("register capabilities: %v", registerErr)
	}
	var logWriter io.Writer
	var logSink logging.Sink
	if *logDir != "" {
		if mkErr := os.MkdirAll(*logDir, 0o755); mkErr != nil {
			log.Fatalf("create log dir: %v", mkErr)
		}
		file, fileErr := os.OpenFile(filepath.Join(*logDir, "platform.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if fileErr != nil {
			log.Fatalf("open log file: %v", fileErr)
		}
		logWriter = file
	}
	if logStore, ok := sink.(store.LogSink); ok {
		logSink = logStore
	}
	logger := logging.New(logWriter, logSink)
	logger.Log(context.Background(), logging.Envelope{Kind: logging.KindSystem, Module: "core", Message: "platform starting"})

	engine.SetHandlers(caps)
	engine.SetSecretRecorder(api.NewAccessSecretRecorder(accessService, tree))
	engine.SetCredentialResolver(api.NewAccessCredentialResolver(accessService, tree))
	engine.SetVerificationRecorder(api.NewAccessVerificationRecorder(accessService, tree))
	engine.SetAudit(runtimeAudit{sink: sink})
	engine.SetLogger(logger)

	auth := api.AuthConfig{
		UserHeader:   *userHeader,
		GroupsHeader: *groupsHeader,
		WriteGroups:  splitList(*writeGroups),
		Audit:        sink,
		Bypass:       *authMode == "off",
	}
	if auth.Bypass {
		log.Print("WARNING auth=off: every caller is anonymous; only for local development")
	}

	server := &http.Server{
		Addr:              *addr,
		Handler:           api.NewRouter(engine, tree, *webDir, auth, api.WithStorage(objectStore), api.WithLanding(sink.(landingapi.Repository)), api.WithAccess(accessService), api.WithTransfer(transferStore), api.WithArtifacts(artifactReader), api.WithExecutions(executionReader), api.WithLogging(logger, logStoreOf(sink)), api.WithVersion(platformVersion(*treeRoot)), api.WithEnabledModules(enabledModules), api.WithUIFragments(apiFragments(plan))),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("ops-platform listening on %s (nodes=%d features=%d)", *addr, len(tree.Nodes), len(tree.Capabilities))
		if serveErr := server.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Fatalf("serve: %v", serveErr)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
	log.Print("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if shutdownErr := server.Shutdown(ctx); shutdownErr != nil {
		log.Printf("shutdown: %v", shutdownErr)
	}
}

// platformVersion reads platform.json; a missing file yields an empty version.
func platformVersion(root string) string {
	version, err := build.PlatformVersion(root)
	if err != nil {
		return ""
	}
	return version
}

// runtimeAudit adapts store.AuditSink to runtime.AuditSink without either
// package importing the other.
type runtimeAudit struct {
	sink store.AuditSink
}

func (a runtimeAudit) RecordAudit(ctx context.Context, record runtime.AuditRecord) error {
	if a.sink == nil {
		return nil
	}
	return a.sink.RecordAudit(ctx, store.AuditEntry{
		Actor:       record.Actor,
		Action:      record.Action,
		ObjectType:  record.ObjectType,
		ObjectID:    record.ObjectID,
		ExecutionID: record.ExecutionID,
		Detail:      record.Detail,
		At:          record.At,
	})
}

// logStoreOf returns the log sink when the store implements it.
func logStoreOf(sink store.AuditSink) store.LogSink {
	if logs, ok := sink.(store.LogSink); ok {
		return logs
	}
	return nil
}

func splitList(value string) []string {
	items := []string{}
	for _, part := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}

// apiFragments converts the builder's resolved fragments into the public API
// contract without making core/api depend on core/internal/build.
func apiFragments(plan *build.Plan) []api.UIFragment {
	if plan == nil {
		return nil
	}
	out := make([]api.UIFragment, 0, len(plan.UIFragments))
	for _, fragment := range plan.UIFragments {
		components := make([]api.UIComponent, 0, len(fragment.Components))
		for _, component := range fragment.Components {
			components = append(components, api.UIComponent{
				Module: component.Module,
				ID:     component.ID,
				File:   component.File,
				Slot:   component.Slot,
			})
		}
		out = append(out, api.UIFragment{
			Module:     fragment.Module,
			Extends:    fragment.Extends,
			ObjectType: fragment.ObjectType,
			Slots:      fragment.Slots,
			Components: components,
		})
	}
	return out
}
