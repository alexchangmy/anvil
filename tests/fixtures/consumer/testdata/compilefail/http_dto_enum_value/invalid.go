package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/models"
)

var _ = httpdto.UserResponse{State: models.LevelBasic}
