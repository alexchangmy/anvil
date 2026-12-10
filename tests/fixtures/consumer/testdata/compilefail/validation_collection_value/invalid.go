package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Check(validation.Distinct[[]int](), context.Background(), []string{"one"}, validation.DefaultLimits())
