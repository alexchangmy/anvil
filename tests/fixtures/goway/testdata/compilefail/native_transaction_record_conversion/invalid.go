package invalid

import "github.com/alexchangmy/anvil/database/orm/rows"

type record struct{ ID int64 }

func escape(source rows.SetQuery[record]) {
	_ = rows.SetQuery[record](rows.TransactionOf(source))
}
