package compilefail

import (
	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/foundation"
)

func invalid(r *cli.Registry, i cli.Invocation, s cli.Streams) {
	_ = cli.Module("commands", foundation.NewKey[string]("commands"), r, i, s)
}
