package invalid

import (
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/typescript"
)

func invalid() { _, _ = typescript.Render(contract.StringJSON[string]()) }
