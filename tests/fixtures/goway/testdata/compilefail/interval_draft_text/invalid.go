package interval_draft_text

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
)

var _ = orm.Set(c.Records.Period, "1 day")
