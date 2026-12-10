package invalid

import (
	"anvil.test/consumer/passwords"
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func bad(proof auth.Proof[recovering.Member, model.ID[recovering.Member]], other auth.AccessScopes[passwords.Account]) {
	proof.WithAccessScopes(other)
}
