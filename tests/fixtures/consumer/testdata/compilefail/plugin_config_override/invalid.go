package compilefail

import (
	"anvil.test/pluginbase"
	"github.com/alexchangmy/anvil/config"
)

type Other struct{ Value string }

var other = config.String("plugins.other.value", func(v *Other) *string { return &v.Value })
var _ = config.Inputs[pluginbase.Settings]{Overrides: []config.Override[pluginbase.Settings]{other.Set("wrong owner")}}
