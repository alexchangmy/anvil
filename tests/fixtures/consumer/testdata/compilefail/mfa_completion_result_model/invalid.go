package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
)

func wrong(ctx context.Context, sessions *multifactor.Sessions, pending secret.String, factor auth.SecondFactor[multifactor.Account, model.ID[multifactor.Account]]) (session.Issued[recovering.Member, model.ID[recovering.Member]], error) {
	return sessions.CompleteMFA(ctx, pending, factor, session.IssueOptions{})
}
