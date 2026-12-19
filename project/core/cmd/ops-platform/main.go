package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"ops-platform/platform/core/api"
	"ops-platform/platform/core/registry"
	"ops-platform/platform/core/runtime"
	"ops-platform/platform/core/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	treeRoot := flag.String("tree", "..", "path to platform tree root")
	webDir := flag.String("web", "shell/dist", "path to built frontend")
	dbPath := flag.String("db", "../data/ops-platform.db", "SQLite database path; empty = memory store")
	schemaPath := flag.String("schema", "store/schema/001_init.sql", "SQLite schema path")
	authMode := flag.String("auth", "proxy", "authorization mode: proxy (reverse-proxy headers) or off (local dev only)")
	userHeader := flag.String("auth-user-header", api.DefaultUserHeader, "identity header injected by the reverse proxy")
	groupsHeader := flag.String("auth-groups-header", api.DefaultGroupsHeader, "group header injected by the reverse proxy")
	writeGroups := flag.String("auth-write-groups", "ops-write,ops-admin", "comma separated groups allowed to call non-safe methods")
	flag.Parse()

	if *authMode != "proxy" && *authMode != "off" {
		log.Fatalf("auth mode must be proxy or off, got %q", *authMode)
	}

	tree, err := registry.Load(*treeRoot)
	if err != nil {
		log.Fatalf("load tree: %v", err)
	}

	var (
		engine *runtime.Engine
		sink   store.AuditSink
	)
	if *dbPath == "" {
		memory := store.NewMemoryStore()
		sink = memory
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
		sink = sqlStore
		engine = runtime.NewEngine(sqlStore)
	}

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
		Handler:           api.NewRouter(engine, tree, *webDir, auth),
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

func splitList(value string) []string {
	items := []string{}
	for _, part := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}
