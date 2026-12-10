package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/recovering"

var member recovering.Member
var _ = orm.Set(recovering.MemberRecords.EmailRevision, member.ID)
