package recovery_revision_owner

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	challenge "github.com/alexchangmy/anvil/auth/challenge"
)

type Other struct{}

var _ = orm.Set(c.Records.Revision, challenge.Revision[Other]{})
