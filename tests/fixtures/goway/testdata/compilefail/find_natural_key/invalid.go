package find_natural_key

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models"
)

var _, _ = orm.Find(nil, nil, c.Records.Table, m.StatusActive)
