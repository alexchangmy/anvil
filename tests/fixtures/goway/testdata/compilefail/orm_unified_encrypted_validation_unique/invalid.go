package invalid

import (
	"anvil.test/goway/models/sensitive"
	dbvalidation "github.com/alexchangmy/anvil/validation/database"
)

var _ = dbvalidation.Unique(nil, sensitive.Vaults.Query(), sensitive.Vaults.Token)
