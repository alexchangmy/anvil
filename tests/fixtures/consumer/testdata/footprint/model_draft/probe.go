package model_draft

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

// Empty checks the replacement for a generated draft: an assignment list.
func Empty(assignments []orm.Assignment[models.LedgerEntry]) bool { return len(assignments) == 0 }
