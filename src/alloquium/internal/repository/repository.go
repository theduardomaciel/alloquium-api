package repository

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgres(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}
