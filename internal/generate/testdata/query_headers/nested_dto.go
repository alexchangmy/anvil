package sample

type Child struct {
	Field string `header:"X-Name"`
}

//anvil:dto
type Input struct {
	Child Child
}
