package invalid

import (
	"github.com/alexchangmy/anvil/auth/lockout"
)

type Email string

func bad(notice lockout.Notice[Email]) { var key int = notice.Key(); _ = key }
