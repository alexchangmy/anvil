package invalid

import (
	"anvil.test/goway/coremodels"
	n "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

type wrapper struct {
	orm.NullableInputText[n.Member, coremodels.LabelInput, coremodels.StoredLabel]
}

func (w wrapper) Set(coremodels.LabelInput) orm.Assignment[n.Member] {
	return orm.Set(n.Members.Name, "redirected")
}

var _ = orm.ConflictSet(wrapper{n.Members.Note}, coremodels.LabelInput{Text: "literal"})
