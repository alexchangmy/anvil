package sample

//anvil:query
type Input struct {
	Field string `query:"-" header:"-"`
}
