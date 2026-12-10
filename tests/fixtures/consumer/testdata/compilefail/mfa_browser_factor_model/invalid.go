package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/model"
)

func wrong(ctx context.Context, browser *multifactor.Browser, factor auth.SecondFactor[recovering.Member, model.ID[recovering.Member]]) {
	_, _ = browser.CompleteMFA(ctx, factor, session.IssueOptions{})
}
