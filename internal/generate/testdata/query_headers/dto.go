package sample

//anvil:dto
type Input struct {
	Field string `json:"-" header:"X-Name"`
}
