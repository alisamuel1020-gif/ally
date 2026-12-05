package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // pgx driver for database/sql
)

// Config holds the database connection parameters.
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// New opens a connection pool to Postgres and verifies it with a ping.
func New(cfg Config) (*sql.DB, error) {
	// Build the connection string (DSN = Data Source Name)
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
	)

	// Open the connection pool — this doesn't connect yet, just prepares
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// Connection pool tuning
	db.SetMaxOpenConns(25)                 // max 25 simultaneous connections
	db.SetMaxIdleConns(5)                  // keep 5 connections warm
	db.SetConnMaxLifetime(5 * time.Minute) // recycle connections every 5 minutes

	// Ping actually opens a connection and confirms Postgres is reachable
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	return db, nil
}
