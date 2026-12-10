package lifecycle_changes

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

func Compare(before, after h.Member) (bool, error) {
	changes, err := orm.Compare(h.Members.Table, value.Set(before), value.Set(after), orm.Set(h.Members.Name, "same"))
	if err != nil {
		return false, err
	}
	name, err := orm.ChangeOf(changes, h.Members.Name)
	if err != nil {
		return false, err
	}
	note, err := orm.NullableChangeOf(changes, h.Members.Note)
	return name.Assigned() || note.Changed(), err
}
