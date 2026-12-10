package invalid

import (
	"anvil.test/consumer/validationrules"
	"github.com/alexchangmy/anvil/validation"
)

var fields = validationrules.RegistrationValidationFields()
var _ = validation.Rules(fields.Email, validation.Enum(validationrules.Business.EnumDescriptor()))
