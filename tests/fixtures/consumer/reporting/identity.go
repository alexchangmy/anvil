package reporting

import (
	"github.com/alexchangmy/anvil/model"
)

// AnvilIdentity preserves the declared stored identity for authentication.
func (m Operator) AnvilIdentity() (model.Identity, error) {
	return OperatorIdentity.ReferenceOf(m).Identity()
}
