package invalid

import (
	"anvil.test/consumer/multifactor"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/secret"
)

func wrong(ctx context.Context, tokens *multifactor.Tokens, pending secret.String, factor auth.SecondFactor[multifactor.Account, string]) {
	_, _ = tokens.CompleteMFA(ctx, pending, factor, token.IssueOptions[multifactor.Account]{})
}
