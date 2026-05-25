package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Nobsmoke123/go-backend-api/internals/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewPostgresConnection() (*sql.DB, error) {
	config := config.LoadConfig()

	db, err := sql.Open("pgx", config.DatabaseURL)

	if err != nil {
		return nil, err
	}

	// Limits maximum open DB connections to prevent DB overload.
	db.SetMaxOpenConns(25)
	// Controls idle connection reuse to improve performance.
	db.SetMaxIdleConns(25)
	// Refereshes old connections periodically to avoid stale connections, LB/network issues.
	db.SetConnMaxLifetime(5 * time.Minute)

	// Ping verifies a connection to the database is still alive, establishing a connection if necessary.
	err = db.Ping()

	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to PostgreSQL")

	return db, nil
}
