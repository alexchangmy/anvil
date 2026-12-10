package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
)

func bad(provider recovering.Provider, name auth.GuardName) {
	auth.DefineRevocation(name, provider, func(context.Context, *database.Tx, model.Reference[recovering.Member, model.ID[recovering.Member]]) (uint64, error) {
		return 0, nil
	})
}
