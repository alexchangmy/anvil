package sample

type Token string

//anvil:query
type Input struct {
	Token `header:"X-Name"`
}
