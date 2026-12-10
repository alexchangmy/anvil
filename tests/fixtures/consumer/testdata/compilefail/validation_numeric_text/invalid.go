package invalid

import "github.com/alexchangmy/anvil/validation"

var _ = validation.Min[string]("10")
