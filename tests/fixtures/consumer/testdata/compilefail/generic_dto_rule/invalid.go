package invalid

import (
	"anvil.test/consumer/genericdto"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Rules(genericdto.EnvelopeValidationFields[genericdto.UserDTO]().Data, validation.Rule[genericdto.ProjectDTO]{})
