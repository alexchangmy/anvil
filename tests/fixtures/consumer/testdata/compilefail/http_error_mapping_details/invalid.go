package invalid

import (
	f "anvil.test/consumer/clientcontracts"
	h "github.com/alexchangmy/anvil/http"
)

var _ = h.MapFailures(f.MemberExists, h.Conflict)
