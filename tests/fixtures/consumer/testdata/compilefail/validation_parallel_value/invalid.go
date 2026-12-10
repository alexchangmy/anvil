package invalid

import (
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Parallel[string](validation.Min(1))
