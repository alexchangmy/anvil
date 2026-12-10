package invalid

import (
	n "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

type wrapper struct {
	orm.InputText[n.Member, string, string]
}

func (w wrapper) Set(int) orm.Assignment[n.Member] {
	return orm.Set(n.Members.Name, "redirected")
}

var _ = orm.ConflictSet(wrapper{n.Members.Name}, int(123))
