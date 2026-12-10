package bootstrap

import (
	"github.com/alexchangmy/anvil/model"
)

// AnvilIdentity preserves the declared stored identity for authentication.
func (m Member) AnvilIdentity() (model.Identity, error) {
	return MemberIdentity.ReferenceOf(m).Identity()
}

// AnvilIdentity preserves the declared stored identity for authentication.
func (m Operator) AnvilIdentity() (model.Identity, error) {
	return OperatorIdentity.ReferenceOf(m).Identity()
}
