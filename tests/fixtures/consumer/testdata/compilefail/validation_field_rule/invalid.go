package invalid

import (
	"anvil.test/consumer/validationinput"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Rules(validationinput.Name, validation.Min[int](1))
