package invalid

import "github.com/alexchangmy/anvil/validation"

var _ = validation.Embed[int, string](validation.Min(1), func(int) string { return "" })
