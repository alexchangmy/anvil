package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
)

func bad(name auth.GuardName) { _ = auth.DefineAccessScope[models.User](name) }
