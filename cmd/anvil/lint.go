package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/alexchangmy/anvil/internal/clidiag"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"io"

	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/internal/noraw"
)

func runLint(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("lint", flag.ContinueOnError)
	flags.SetOutput(stderr)
	noRaw := flags.Bool("no-raw", false, "best-effort source-policy check for raw SQL calls (including signature-matched function values); not a runtime proof")
	if err := cli.ParseFlags(flags, args); err != nil {
		return err
	}
	if !*noRaw {
		return clidiag.Usage("lint requires --no-raw; usage: anvil lint --no-raw ./...")
	}
	diagnostics, err := noraw.Check(ctx, ".", flags.Args())
	if err != nil {
		return err
	}
	if err := printFindings(stdout, ".", diagnostics); err != nil {
		return err
	}
	if len(diagnostics) > 0 {
		return safeerror.New(fmt.Sprintf("no-raw: %d raw SQL call site(s)", len(diagnostics)))
	}
	return nil
}
