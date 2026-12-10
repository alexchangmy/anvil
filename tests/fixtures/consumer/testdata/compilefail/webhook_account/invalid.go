package invalid

import (
	"anvil.test/consumer/security"
	"github.com/alexchangmy/anvil/webhook"
)

func bad(delivery webhook.Delivery[security.BillingAccountID]) {
	var account security.CustomerAccountID = delivery.Account()
	_ = account
}
