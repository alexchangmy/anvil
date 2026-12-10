package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
)

var guard auth.Guard[models.Order]
var _ = authenticating.ViewAccount.Authorize(context.Background(), guard)
