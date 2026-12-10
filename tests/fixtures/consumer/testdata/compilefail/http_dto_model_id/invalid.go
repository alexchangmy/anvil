package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
)

var _ = httpdto.UserResponse{ID: model.ID[models.Order]{}}
