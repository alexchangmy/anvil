package invalid

import (
	"anvil.test/consumer/messaging"
)

func wrong(raw string) { _ = messaging.MemberChange{Email: raw} }
