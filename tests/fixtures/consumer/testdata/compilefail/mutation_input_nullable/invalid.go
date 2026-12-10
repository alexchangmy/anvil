package invalid

import (
	"anvil.test/consumer/inputqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

func invalid(w *orm.Write[inputqueries.Member]) {
	var _ value.Optional[value.Nullable[inputqueries.StoredLabel]] = orm.WriteNullableGet(w, func() func(arg0 inputqueries.LabelInput) orm.Assignment[inputqueries.Member] {
		receiver := inputqueries.Members.Note
		return func(arg0 inputqueries.LabelInput) orm.Assignment[inputqueries.Member] {
			return orm.Set(receiver, arg0)
		}
	}())
}
