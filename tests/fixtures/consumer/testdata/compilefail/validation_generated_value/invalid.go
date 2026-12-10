package invalid

import (
	"anvil.test/consumer/httpdto"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

var wrong validation.Rule[value.Optional[int]]
var _ = validation.Rules(httpdto.UpdateUserValidationFields().Email, wrong)
