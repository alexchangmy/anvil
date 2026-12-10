package invalid

import "anvil.test/consumer/unions"

var _, _ = unions.PaymentMethodFromCard(unions.BankDTO{})
