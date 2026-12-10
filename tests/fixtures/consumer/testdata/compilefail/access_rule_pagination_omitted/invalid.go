package invalid

import (
	"anvil.test/consumer/httppagination"
	http "github.com/alexchangmy/anvil/http"
	pagination "github.com/alexchangmy/anvil/http/pagination"
)

var binding http.GuardBinding[httppagination.Actor]
var _ = pagination.Authenticated(httppagination.GuardedList, binding)
