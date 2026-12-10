package timequeries

import (
	"github.com/alexchangmy/anvil/database/orm"
)

var memberFields MemberTable

func init() { memberFields = Members }

func memberHooks() orm.Hooks[Member] { return ormMemberHooks(memberFields) }
