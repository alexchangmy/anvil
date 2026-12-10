package invalid

import (
	"anvil.test/consumer/passwords"
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func bad(provider recovering.Provider, other auth.Revocation[passwords.Account, model.ID[passwords.Account]]) {
	auth.NewRevocations(provider, other)
}
