package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

var _ = validation.Check(validation.Optional(validation.Min[int](1)), context.Background(), value.Set("wrong"), validation.DefaultLimits())
