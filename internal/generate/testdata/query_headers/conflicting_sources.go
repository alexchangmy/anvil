package sample

//anvil:query
type Input struct {
	Field string `query:"q" header:"X-Name"`
}
