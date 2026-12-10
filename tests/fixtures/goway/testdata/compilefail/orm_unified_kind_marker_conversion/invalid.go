package invalid

import "github.com/alexchangmy/anvil/database/orm"

var _ orm.RequiredTextKind = orm.RequiredTextKind(orm.RequiredEnumKind{})
