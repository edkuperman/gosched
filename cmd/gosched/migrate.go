package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/edkuperman/gosched/pkg/goschedclient_mssql"
)

func migrateCmd() error {
	backend := os.Getenv("GOSCHED_BACKEND")
	if backend == "" {
		backend = "mssql"
	}

	switch backend {
	case "mssql":
		db, err := goschedclient_mssql.OpenFromEnv()
		if err != nil {
			return err
		}
		defer db.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		return goschedclient_mssql.MigrateUp(ctx, db)
	default:
		return fmt.Errorf("unsupported backend: %s", backend)
	}
}