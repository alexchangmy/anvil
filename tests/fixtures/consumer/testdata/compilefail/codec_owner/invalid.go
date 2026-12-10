package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/model"
)

var orderID model.ID[models.Order]
var invalid = codec.ID[models.User]().Scan(&orderID)
