package invalid

import (
	"anvil.test/consumer/validationinput"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Compare(validationinput.Name, validationinput.Age, validation.Same[string]())
