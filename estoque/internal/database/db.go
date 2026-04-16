package database

import (
	"fmt"

	_ "github.com/jackc/pgx/stdlib"
	"github.com/jmoiron/sqlx"
)

func NewDB() (*sqlx.DB, error) {

	DB_USER := "postgres"
	DB_PASS := "postgres"
	DB_HOST := "localhost"
	DB_DATABASE := "estoque_db"


	db, err := sqlx.Connect("pgx", fmt.Sprintf("user=%s dbname=%s host=%s password=%s sslmode=disable", DB_USER, DB_DATABASE, DB_HOST, DB_PASS))
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(30)
	db.SetMaxIdleConns(10)	
	return db, nil
}

