package invalid

import (
	n "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

type wrapper struct {
	orm.InputText[n.Member, string, string]
}

func (w wrapper) SetNull() orm.Assignment[n.Member] {
	return orm.Set(n.Members.Name, "redirected")
}

var _ = orm.ConflictNull(wrapper{n.Members.Name})
