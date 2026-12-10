package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
)

var wrong validation.Rule[model.ID[models.Order]]
var _ = validation.Rules(httpdto.UserResponseValidationFields().ID, wrong)
