package recovery_revision_identity

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	model "github.com/alexchangmy/anvil/model"
)

var _ = orm.Set(c.Records.Revision, model.ID[c.Record]{})
