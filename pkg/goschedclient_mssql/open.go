package goschedclient_mssql

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/microsoft/go-mssqldb"
)

func OpenFromEnv() (*sql.DB, error) {
	conn := os.Getenv("MSSQL_CONN")
	if conn == "" {
		return nil, fmt.Errorf("MSSQL_CONN is required for mssql backend")
	}

	db, err := sql.Open("sqlserver", conn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}