package binary_comparison_type

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
)

var _ = orm.Eq(c.Records.Body, "text")
