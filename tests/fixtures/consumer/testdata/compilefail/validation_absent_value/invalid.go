package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

var _ = validation.Check(validation.Absent[string](), context.Background(), value.Set(1), validation.DefaultLimits())
