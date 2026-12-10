package invalid

import (
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type Input struct{ Flag value.Optional[bool] }

var field = validation.DefineField("flag", func(v Input) value.Optional[bool] { return v.Flag })
var _ = validation.Rules(field, validation.Prohibited[int]())
