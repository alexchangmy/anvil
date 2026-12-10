package invalid

import "github.com/alexchangmy/anvil/validation"

type Code string
type Other string

var _ = validation.StartsWith[Code](Other("00"))
