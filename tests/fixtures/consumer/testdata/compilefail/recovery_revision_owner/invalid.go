package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/challenge"
)

type Other struct{}

var _ = orm.Set(recovering.MemberRecords.EmailRevision, challenge.Revision[Other]{})
