package invalid

import (
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type Input struct{ Count value.Optional[int] }

var field = validation.DefineField("count", func(v Input) value.Optional[int] { return v.Count })
var _ = validation.Rules(field, validation.Required[string]())
