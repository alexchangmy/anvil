package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/softqueries"

var _ = softqueries.MemberLinks.Groups.OnlyTrashedPivot().WherePivot(orm.Eq(softqueries.Members.Name, "wrong model"))
