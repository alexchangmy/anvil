package compilefail

import (
	"anvil.test/plugindep"
	"context"
	"github.com/alexchangmy/anvil/plugin/scaffold"
)

func invalid(value *scaffold.Scaffold[plugindep.ScaffoldInput]) {
	_, _ = value.Render(context.Background(), "wrong input")
}
