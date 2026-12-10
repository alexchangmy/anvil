package invalid

import (
	"anvil.test/consumer/httpdto"
	"context"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Check(validation.Rules(httpdto.UpdateUserValidationFields().Email, validation.Optional(validation.NonBlank[string]())), context.Background(), httpdto.UserResponse{}, validation.DefaultLimits())
