package sample

import "github.com/alexchangmy/anvil/value"

//anvil:query
type Input struct {
	Field value.Nullable[string] `header:"X-Name"`
}
