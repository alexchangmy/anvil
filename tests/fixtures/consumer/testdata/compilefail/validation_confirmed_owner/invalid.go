package invalid

import (
	"anvil.test/consumer/validationrules"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Confirmed(validationrules.RegistrationValidationFields().Email, validation.DefineField("name", func(v int) string { return "" }))
