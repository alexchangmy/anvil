package invalid

import (
	"github.com/alexchangmy/anvil/attachments"
)

func invalid(raw string) { _ = attachments.Policy{Disk: raw} }
