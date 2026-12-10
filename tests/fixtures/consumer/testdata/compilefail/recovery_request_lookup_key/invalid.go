package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/challenge"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

var _ = challenge.RequestCallbacks[recovering.Member, model.ID[recovering.Member], string, challenge.PasswordReset]{Lookup: func(context.Context, string) (value.Optional[model.Reference[recovering.Member, string]], error) {
	return value.Optional[model.Reference[recovering.Member, string]]{}, nil
}}
