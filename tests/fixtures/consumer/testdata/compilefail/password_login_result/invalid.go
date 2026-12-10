package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func bad(result auth.PasswordResult[passwords.Account, model.ID[passwords.Account]]) {
	var proof auth.Proof[models.User, model.ID[models.User]] = result.Proof()
	_ = proof
}
