package invalid

import (
	"anvil.test/consumer/clientcontracts"
	"github.com/alexchangmy/anvil/database"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// A detailed declaration needs a payload, so it cannot answer a translation.
var _ = anvilhttp.AnswerWith(clientcontracts.MemberExists, database.UniqueViolation)
