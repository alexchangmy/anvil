package sample

type Token string

func (Token) MarshalText() string { return "" }

//anvil:query
type Input struct {
	Field Token `header:"X-Name"`
}
