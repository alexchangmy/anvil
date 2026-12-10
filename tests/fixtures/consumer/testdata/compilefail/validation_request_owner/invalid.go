package invalid

import (
	"anvil.test/consumer/validationinput"
	"github.com/alexchangmy/anvil/validation"
)

type Other struct{ Name string }

var field = validation.DefineField("name", func(p Other) string { return p.Name })
var _ = validation.All[validationinput.Request](validation.Rules(field, validation.NonBlank[string]()))
