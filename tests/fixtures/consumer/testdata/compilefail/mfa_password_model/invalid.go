package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func wrong(ctx context.Context, factors *multifactor.Factors, password auth.PasswordResult[recovering.Member, model.ID[recovering.Member]]) {
	_, _ = factors.Enroll(ctx, password)
}
