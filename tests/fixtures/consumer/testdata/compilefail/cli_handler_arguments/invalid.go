package compilefail

import (
	"anvil.test/consumer/tooling"
	"context"
	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/foundation"
)

func invalid() {
	_, _ = tooling.Greet.Declare(func(foundation.Resolver) (cli.Handler[string], error) {
		return func(context.Context, string, cli.Streams) error { return nil }, nil
	})
}
