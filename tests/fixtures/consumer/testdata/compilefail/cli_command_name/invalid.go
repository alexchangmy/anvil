package compilefail

import (
	"anvil.test/consumer/tooling"
	"github.com/alexchangmy/anvil/cli"
)

func invalid(name string, decode cli.Decoder[tooling.Greeting]) {
	_ = cli.Define(name, "greeting", decode)
}
