package invalid

import (
	"anvil.test/consumer/security"
	"context"
	"github.com/alexchangmy/anvil/webhook"
)

func bad(verifier *webhook.Verifier[security.BillingAccountID], delivery webhook.Delivery[security.CustomerAccountID]) {
	_, _ = verifier.WithDelivery(context.Background(), delivery)
}
