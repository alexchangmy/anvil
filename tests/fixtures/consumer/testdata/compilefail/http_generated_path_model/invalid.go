package invalid

import (
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
)

var _ = httpkernel.UserPath{User: model.ID[models.Order]{}}
