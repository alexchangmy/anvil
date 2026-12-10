package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func bad(provider auth.Provider[models.User, model.ID[models.User]], strategy auth.Strategy[models.Group, model.ID[models.User]]) {
	_ = auth.DefineGuard("users", provider, strategy)
}
