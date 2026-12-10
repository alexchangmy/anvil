package invalid

import (
	"anvil.test/consumer/httpdto"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

var fields = httpdto.UpdateUserValidationFields()
var comparator validation.Rule[validation.Pair[value.Optional[string]]]
var _ = validation.Compare(fields.Email, fields.Nickname, comparator)
