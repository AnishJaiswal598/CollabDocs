package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"collabDocs/ent"

	"entgo.io/ent/dialect"
	sql2 "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// entClient is the global Ent client used by persistence helpers.
var entClient *ent.Client

func loadEnv() {
    if err := godotenv.Load(); err != nil {
        fmt.Println("warning: .env not loaded:", err)
    } else {
        fmt.Println(".env loaded from working directory")
    }
}

func openDB(ctx context.Context) (*ent.Client, error) {
    // Ensure .env is loaded from the current working directory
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
