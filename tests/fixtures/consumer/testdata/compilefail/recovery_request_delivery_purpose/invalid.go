package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/challenge"
	"github.com/alexchangmy/anvil/auth/emailverification"
	"github.com/alexchangmy/anvil/model"
)

var _ = challenge.RequestCallbacks[recovering.Member, model.ID[recovering.Member], string, challenge.PasswordReset]{Deliver: func(context.Context, emailverification.Issued[recovering.Member]) error { return nil }}
