package invalid

import (
	"github.com/alexchangmy/anvil/email"
	"github.com/alexchangmy/anvil/jobs"
)

func invalid(mailers *email.Mailers, name jobs.ConnectionName) { _, _ = mailers.Mailer(name) }
