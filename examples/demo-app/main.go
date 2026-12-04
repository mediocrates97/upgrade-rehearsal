// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Demo is a deliberately small application with one skipped-release migration bug.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "healthcheck" {
		client := http.Client{Timeout: time.Second}
		response, err := client.Get("http://127.0.0.1:8080/healthz")
		if err != nil {
			return fmt.Errorf("healthcheck: %w", err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("healthcheck: status %d", response.StatusCode)
		}
		return nil
	}
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	if len(args) == 1 && args[0] == "schema-version" {
		var version string
		if err := db.QueryRowContext(ctx, "SELECT version FROM schema_version WHERE id = 1").Scan(&version); err != nil {
			return fmt.Errorf("read schema version: %w", err)
		}
		fmt.Println(version)
		return nil
	}
	if len(args) != 0 {
		return fmt.Errorf("unknown command %q", args[0])
	}
	version := os.Getenv("APP_VERSION")
	if err := migrate(ctx, db, version); err != nil {
		return fmt.Errorf("migration %s failed: %w", version, err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /customers", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), "SELECT email FROM customers ORDER BY id")
		if err != nil {
			http.Error(w, "cannot list customers", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		customers := make([]string, 0)
		for rows.Next() {
			var email string
			if err := rows.Scan(&email); err != nil {
				http.Error(w, "cannot read customer", http.StatusInternalServerError)
				return
			}
			customers = append(customers, email)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "cannot list customers", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(customers)
	})
	log.Printf("demo version %s listening on :8080", version)
	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}

func migrate(ctx context.Context, db *sql.DB, version string) error {
	statements, err := migrationStatements(version)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}
	defer tx.Rollback()
	for i, statement := range statements {
		if i == len(statements)-1 {
			_, err = tx.ExecContext(ctx, statement, version)
		} else {
			_, err = tx.ExecContext(ctx, statement)
		}
		if err != nil {
			return fmt.Errorf("statement %d: %w", i+1, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	return nil
}

func migrationStatements(version string) ([]string, error) {
	if version != "1.0.0" && version != "1.1.0" && version != "1.2.0" && version != "2.0.0" {
		return nil, fmt.Errorf("unsupported version %q", version)
	}
	statements := []string{
		`CREATE TABLE IF NOT EXISTS customers (id bigserial PRIMARY KEY, email text NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS schema_version (id integer PRIMARY KEY, version text NOT NULL)`,
	}
	if version != "1.0.0" {
		statements = append(statements, `CREATE TABLE IF NOT EXISTS orders (id bigserial PRIMARY KEY, customer_id bigint NOT NULL REFERENCES customers(id))`)
	}
	if version == "1.2.0" || version == "2.0.0" {
		statements = append(statements,
			`ALTER TABLE customers ADD COLUMN IF NOT EXISTS email_normalized text`,
			`CREATE OR REPLACE FUNCTION normalize_customer_email() RETURNS trigger AS $$ BEGIN NEW.email_normalized := lower(NEW.email); RETURN NEW; END $$ LANGUAGE plpgsql`,
			`DROP TRIGGER IF EXISTS customers_normalize_email ON customers`,
			`CREATE TRIGGER customers_normalize_email BEFORE INSERT OR UPDATE ON customers FOR EACH ROW EXECUTE FUNCTION normalize_customer_email()`,
		)
	}
	if version == "1.2.0" {
		statements = append(statements, `UPDATE customers SET email_normalized = lower(email) WHERE email_normalized IS NULL`)
	}
	if version == "2.0.0" {
		statements = append(statements, `ALTER TABLE customers ALTER COLUMN email_normalized SET NOT NULL`)
	}
	statements = append(statements, `INSERT INTO schema_version (id, version) VALUES (1, $1) ON CONFLICT (id) DO UPDATE SET version = EXCLUDED.version`)
	return statements, nil
}
