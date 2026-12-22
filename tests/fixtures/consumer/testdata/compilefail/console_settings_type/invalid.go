package compilefail

import (
	"context"

	"anvil.test/consumer/applicationconsole"
	"anvil.test/consumer/startupconfig"

	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/console"
)

func invalid() {
	command := console.Configured("other", "Wrong settings", console.Arguments[applicationconsole.GreetArgs]{},
		func(context.Context, startupconfig.Settings, applicationconsole.GreetArgs, cli.Streams) error {
			return nil
		})
	_, _ = console.New(".", applicationconsole.Application(), command)
}
