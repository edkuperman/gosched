package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/edkuperman/gosched/pkg/goschedclient"
)

type ExecPayload struct {
	Type           string            `json:"type"` // must be "exec"
	Command        string            `json:"command"`
	Args           []string          `json:"args,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"`
	WorkingDir     string            `json:"working_dir,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
}

type Config struct {
	WorkerID   string
	PollEvery  time.Duration // e.g. 250ms
}

func Start(ctx context.Context, c goschedclient.Client, cfg Config) {
	if cfg.WorkerID == "" {
		cfg.WorkerID = "gosched-internal"
	}
	if cfg.PollEvery <= 0 {
		cfg.PollEvery = 250 * time.Millisecond
	}

	t := time.NewTicker(cfg.PollEvery)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run, err := c.ClaimNextRun(ctx, cfg.WorkerID, time.Now().UTC())
			if err != nil {
				// keep going; in real life log this
				continue
			}
			if run == nil {
				continue
			}

			ok, msg := execute(run.Payload)
			_ = c.CompleteRun(ctx, run.RunID, ok, msg, time.Now().UTC())
		}
	}
}

func execute(payload string) (bool, *string) {
	var base struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal([]byte(payload), &base); err != nil {
		s := "invalid payload json: " + err.Error()
		return false, &s
	}
	if base.Type != "exec" {
		s := "unsupported payload type: " + base.Type
		return false, &s
	}

	var p ExecPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		s := "invalid exec payload: " + err.Error()
		return false, &s
	}
	if p.Command == "" {
		s := "exec payload missing command"
		return false, &s
	}

	timeout := 30 * time.Second
	if p.TimeoutSeconds > 0 && p.TimeoutSeconds <= 3600 {
		timeout = time.Duration(p.TimeoutSeconds) * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, p.Command, p.Args...)
	if p.WorkingDir != "" {
		cmd.Dir = p.WorkingDir
	}

	cmd.Env = os.Environ()
	for k, v := range p.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		s := "command timed out"
		return false, &s
	}
	if err != nil {
		s := err.Error()
		if len(out) > 0 {
			// keep error small for DB
			if len(out) > 800 {
				out = out[:800]
			}
			s = s + " | output: " + string(out)
		}
		return false, &s
	}
	return true, nil
}