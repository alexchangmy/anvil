package main

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/alexchangmy/anvil/cli"
)

func TestRoutesDeadlineExitCode(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	err := runRoutes(ctx, []string{"check", "--dir", t.TempDir()}, io.Discard, io.Discard)
	if cli.Status(err) != cli.TimedOut {
		t.Fatalf("deadline status %d: %v", cli.Status(err), err)
	}
}
