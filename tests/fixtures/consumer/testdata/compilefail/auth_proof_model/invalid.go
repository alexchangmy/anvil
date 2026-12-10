package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func bad(proof auth.Proof[models.User, model.ID[models.User]]) {
	var wrong auth.Proof[models.Group, model.ID[models.User]] = proof
	_ = wrong
}
