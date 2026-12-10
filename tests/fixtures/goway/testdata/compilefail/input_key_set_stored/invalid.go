package input_key_set_stored

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/model"
)

var _ = orm.Set(m.KeyRecords.ID, model.ID[m.KeyRecord]{})
