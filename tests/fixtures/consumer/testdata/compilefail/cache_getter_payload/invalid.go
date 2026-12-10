package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/mutatorqueries"
)

func wrong(member mutatorqueries.Member) caching.Profile { return caching.Profile{Email: member.Email} }
