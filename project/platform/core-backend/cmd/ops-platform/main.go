package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"ops-platform/platform/core-backend/internal/api"
	"ops-platform/platform/core-backend/internal/manifest"
	"ops-platform/platform/core-backend/internal/store"
	"ops-platform/platform/core-backend/internal/task"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	treeRoot := flag.String("tree", "..", "path to platform tree root")
	webDir := flag.String("web", "../core-frontend/dist", "path to built frontend")
	dbPath := flag.String("db", "../data/ops-platform.db", "SQLite database path; empty = memory store")
	schemaPath := flag.String("schema", "../core-db/schema/001_init.sql", "SQLite schema path")
	flag.Parse()

	registry, err := manifest.Load(*treeRoot)
	if err != nil {
		log.Fatalf("load tree: %v", err)
	}
	var engine *task.Engine
	if *dbPath == "" {
		engine = task.NewEngine()
	} else {
		sqlStore, storeErr := store.NewSQLite(*dbPath)
		if storeErr != nil {
			log.Fatalf("open sqlite: %v", storeErr)
		}
		defer func() { _ = sqlStore.Close() }()
		if migrateErr := sqlStore.Migrate(context.Background(), *schemaPath); migrateErr != nil {
			log.Fatalf("migrate sqlite: %v", migrateErr)
		}
		engine = task.NewEngine(sqlStore)
	}

	server := &http.Server{
		Addr:              *addr,
		Handler:           api.NewRouter(engine, registry, *webDir),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("ops-platform listening on %s (nodes=%d features=%d)", *addr, len(registry.Nodes), len(registry.Capabilities))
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
