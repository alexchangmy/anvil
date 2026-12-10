package invalid

import "github.com/alexchangmy/anvil/http/pagination"

var _ = pagination.SimpleMeta{}.Total
