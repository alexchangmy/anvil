package sample

//anvil:form
type Input struct {
	Field string `form:"-" header:"X-Name"`
}
