package invalid

import (
	"anvil.test/consumer/passwords"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/value"
)

var _ = auth.PasswordModel[recovering.Member, string]{Lock: func(context.Context, *database.Tx, recovering.Member) (value.Optional[passwords.Account], error) {
	return value.Optional[passwords.Account]{}, nil
}}
