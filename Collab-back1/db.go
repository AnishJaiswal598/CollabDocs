package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"collabDocs/ent"

	"entgo.io/ent/dialect"
	sql2 "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// entClient is the global Ent client used by persistence helpers.
var entClient *ent.Client

func loadEnv() {
    candidates := []string{".env"}

    if wd, err := os.Getwd(); err == nil {
        candidates = append(candidates, filepath.Join(wd, ".env"))
        for parent := filepath.Dir(wd); parent != wd && parent != "" && parent != "."; parent = filepath.Dir(parent) {
            candidates = append(candidates, filepath.Join(parent, ".env"))
            wd = parent
        }
    }

    seen := map[string]bool{}
    for _, candidate := range candidates {
        if seen[candidate] {
            continue
        }
        seen[candidate] = true

        if _, err := os.Stat(candidate); err != nil {
            continue
        }

        if err := godotenv.Load(candidate); err != nil {
            fmt.Printf("warning: failed to load .env from %s: %v\n", candidate, err)
            continue
        }

        fmt.Printf(".env loaded from %s\n", candidate)
        return
    }

}

func openDB(ctx context.Context) (*ent.Client, error) {
    // Ensure .env is loaded from the current working directory or its parents.
    loadEnv()

    // Print current working directory and whether DATABASE_URL is present (masked)
    if wd, err := os.Getwd(); err == nil {
        fmt.Println("working dir:", wd)
    }
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        fmt.Println("DATABASE_URL is empty after loading .env and environment")
        return nil, fmt.Errorf("DATABASE_URL is not set")
    }
    // Mask value for logs (do not print credentials in full)
    masked := databaseURL
    if len(masked) > 12 {
        masked = masked[:6] + "..." + masked[len(masked)-6:]
    }
    fmt.Println("DATABASE_URL present (masked):", masked)

    db, err := sql.Open("pgx", databaseURL)
    if err != nil {
        return nil, fmt.Errorf("opening database: %w", err)
    }

    drv := sql2.OpenDB(dialect.Postgres, db)
    client := ent.NewClient(ent.Driver(drv))
    // assign global client for package-level persistence helpers
    entClient = client

    if err := client.Schema.Create(ctx); err != nil {
        return nil, fmt.Errorf("creating schema: %w", err)
    }
    return client, nil
}
