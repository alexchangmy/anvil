package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/validation"
)

var text string
var _ = validation.Check(validation.Pointer(validation.Min(1)), context.Background(), &text, validation.DefaultLimits())
