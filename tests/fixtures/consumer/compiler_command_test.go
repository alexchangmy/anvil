package consumer_test

import (
	"os/exec"

	"github.com/alexchangmy/anvil/tests/oracle"
)

// The go command starts compiler children. The shared owner cancels them with
// their command, so a timed-out negative example leaves no compilation running.
func configureCompilerCommand(cmd *exec.Cmd) { oracle.ConfigureCommand(cmd) }
