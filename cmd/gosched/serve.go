package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/edkuperman/gosched/internal/api"
	"github.com/edkuperman/gosched/internal/runner"
	"github.com/edkuperman/gosched/pkg/goschedclient"
	"github.com/edkuperman/gosched/pkg/goschedclient_mssql"
)

func serveCmd() error {
	backend := os.Getenv("GOSCHED_BACKEND")
	if backend == "" {
		backend = "mssql"
	}

	var c goschedclient.Client
	var closeFn func() error = func() error { return nil }

	switch backend {
	case "mssql":
		db, err := goschedclient_mssql.OpenFromEnv()
		if err != nil {
			return err
		}
		closeFn = db.Close
		c = goschedclient_mssql.New(db)
	default:
		return fmt.Errorf("unsupported backend: %s", backend)
	}
	defer func() { _ = closeFn() }()

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":18080"
	}

	runInternal := os.Getenv("GOSCHED_INTERNAL_RUNNER") == "1"
	if runInternal {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		go runner.Start(ctx, c, runner.Config{
			WorkerID:  "gosched-internal",
			PollEvery: 250 * time.Millisecond,
		})
	}

	return http.ListenAndServe(addr, api.Routes(c))
}
