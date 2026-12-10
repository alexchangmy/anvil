package sample

//anvil:query
type Input struct {
	Field map[string]string `header:"X-Name"`
}
