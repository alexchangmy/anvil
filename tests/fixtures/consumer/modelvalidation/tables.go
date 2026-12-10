package modelvalidation

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/softqueries"
)

// Validation uses the model owner’s columns and stored key types.
var (
	Users         = models.Users
	Countries     = models.Countries
	LedgerEntries = models.LedgerEntries
	Groups        = softqueries.Groups
)
