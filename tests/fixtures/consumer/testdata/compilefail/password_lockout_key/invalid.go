package invalid

import (
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/auth/lockout"
)

func bad(login *passwords.Login, th lockout.Throttle[int]) { login.WithLockout(th) }
