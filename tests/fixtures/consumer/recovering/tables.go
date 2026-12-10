package recovering

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

var memberFields MemberTable

func init() { memberFields = MemberRecords }

func memberHooks() orm.Hooks[Member] { return ormMemberHooks(memberFields) }

// MemberIdentity preserves the persisted model and key identity. Example: MemberIdentity.ReferenceOf(member).
var MemberIdentity = orm.IdentityOf(MemberRecords.Table, MemberRecords.Key())

// AnvilIdentity preserves stored attribution for authentication and recovery.
func (m Member) AnvilIdentity() (model.Identity, error) {
	return MemberIdentity.ReferenceOf(m).Identity()
}
