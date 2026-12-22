package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/example/sqli-lab-go/internal/config"
	"github.com/example/sqli-lab-go/internal/db/generated"
	"github.com/example/sqli-lab-go/internal/handlers"
	"github.com/example/sqli-lab-go/internal/session"
)

func main() {
	cfg := config.Load()
	db, err := connectWithRetry(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	schema, err := os.ReadFile("db/schema.sql")
	if err != nil {
		log.Fatalf("read schema: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), string(schema)); err != nil {
		log.Fatalf("apply schema: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `INSERT INTO secrets(id, flag) VALUES (1, $1) ON CONFLICT (id) DO NOTHING`, cfg.LabFlag); err != nil {
		log.Fatalf("seed lab flag: %v", err)
	}

	q := generated.New(db)
	sessions := session.New(cfg.SessionSecret)
	h, err := handlers.New(db, q, sessions, cfg.Vulnerable)
	if err != nil {
		log.Fatalf("load templates: %v", err)
	}

	server := &http.Server{Addr: ":" + cfg.Port, Handler: h.Routes(), ReadHeaderTimeout: 5 * time.Second}
	mode := "SECURED"
	if cfg.Vulnerable {
		mode = "VULNERABLE — local lab only"
	}
	log.Printf("SQLi Lab listening on :%s (%s)", cfg.Port, mode)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func connectWithRetry(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for {
		if err = db.PingContext(ctx); err == nil {
			return db, nil
		}
		select {
		case <-ctx.Done():
			db.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
