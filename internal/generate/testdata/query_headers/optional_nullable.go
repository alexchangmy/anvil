package sample

import "github.com/alexchangmy/anvil/value"

//anvil:query
type Input struct {
	Field value.Optional[value.Nullable[string]] `header:"X-Name"`
}
