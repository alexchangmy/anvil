package invalid

import (
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type Input struct {
	Text value.Optional[value.Nullable[string]]
}

var field = validation.DefineField("text", func(v Input) value.Optional[value.Nullable[string]] { return v.Text })
var _ = validation.Rules(field, validation.Required[string]())
