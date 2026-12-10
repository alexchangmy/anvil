// Package identity supplies generated storage declarations with explicit auth identity adapters.
package identity

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

// Member is an auth subject. Example: Member{ID: id}.
//
//anvil:model table=identity_members var=Members key=ID identity=false
type Member struct{ ID model.ID[Member] }

// Other is a distinct reference owner. Example: Other{ID: id}.
//
//anvil:model table=identity_others var=Others key=ID identity=false
type Other struct{ ID model.ID[Other] }

// MemberIdentity retains the stored model and key. Example: MemberIdentity.ReferenceOf(member).
var MemberIdentity = orm.IdentityOf(Members.Table, Members.Key())

// OtherIdentity retains the distinct owner. Example: OtherIdentity.ReferenceOf(other).
var OtherIdentity = orm.IdentityOf(Others.Table, Others.Key())

// AnvilIdentity implements the auth subject contract without generated methods.
// Example: identity, err := member.AnvilIdentity().
func (m Member) AnvilIdentity() (model.Identity, error) {
	return MemberIdentity.ReferenceOf(m).Identity()
}

// AnvilIdentity implements the other subject's auth contract.
// Example: identity, err := other.AnvilIdentity().
func (m Other) AnvilIdentity() (model.Identity, error) {
	return OtherIdentity.ReferenceOf(m).Identity()
}
