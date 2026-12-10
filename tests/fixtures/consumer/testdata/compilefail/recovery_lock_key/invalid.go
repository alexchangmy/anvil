package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/passwordreset"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

var _ = passwordreset.Model[recovering.Member, model.ID[recovering.Member]]{Lock: func(context.Context, *database.Tx, string) (value.Optional[recovering.Member], error) {
	return value.Optional[recovering.Member]{}, nil
}}
