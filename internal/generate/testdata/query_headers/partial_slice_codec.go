package sample

type Tokens []string

func (Tokens) MarshalText() ([]byte, error) { return nil, nil }

//anvil:query
type Input struct {
	Field Tokens `header:"X-Name"`
}
