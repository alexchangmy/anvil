package nested_field_owner

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models"
	orm "github.com/alexchangmy/anvil/database/orm"
)

var _ orm.Key[m.User, c.Code] = c.Records.Code
