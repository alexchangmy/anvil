package sample

import "github.com/alexchangmy/anvil/value"

//anvil:query
type Input struct {
	Field value.Optional[[]string] `header:"X-Name"`
}
