package database

import (
	"database/sql"
	"fmt"

	"github.com/Nobsmoke123/go-backend-api/internals/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewPostgresConnection() (*sql.DB, error) {
	config := config.LoadConfig()

	db, err := sql.Open("pgx", config.DatabaseURL)

	if err != nil {
		return nil, err
	}

	err = db.Ping()

	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to PostgreSQL")

	return db, nil
}
