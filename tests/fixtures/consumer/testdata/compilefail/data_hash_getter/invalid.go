package invalid

import (
	"anvil.test/consumer/redisdata"
)

func wrong(raw string) redisdata.Profile { return redisdata.Profile{Email: raw} }
