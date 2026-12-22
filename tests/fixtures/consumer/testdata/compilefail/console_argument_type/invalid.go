package compilefail

import (
	"context"

	"anvil.test/consumer/applicationconsole"
	"anvil.test/consumer/bootstrap"

	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/console"
)

func invalid() {
	_ = console.Configured("other", "Wrong arguments", console.Arguments[applicationconsole.GreetArgs]{},
		func(context.Context, bootstrap.Settings, applicationconsole.PingArgs, cli.Streams) error { return nil })
}
