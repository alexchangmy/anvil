package invalid

import (
	"anvil.test/consumer/httpdto"
	"github.com/alexchangmy/anvil/value"
)

var _ = httpdto.UpdateUser{Nickname: value.Set("missing nullable wrapper")}
