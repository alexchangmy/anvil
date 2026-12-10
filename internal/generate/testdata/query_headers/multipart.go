package sample

//anvil:multipart
type Input struct {
	Field string `form:"-" header:"X-Name"`
}
