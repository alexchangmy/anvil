package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	f "anvil.test/consumer/transactionqueries"
	"context"
	"github.com/alexchangmy/anvil/database"

	"github.com/alexchangmy/anvil/database/orm/rows"
)

type a struct{}
type b struct{}

var source = rows.AsTransaction[a](rows.TransactionCTE("claimed", rows.LockedRecord(orm.Lock(f.Records.Query()))), "claim")
var selected = rows.SelectTransactionRecord(source, rows.TransactionScope(source))
var _ context.Context
var _ *database.Tx

var definition = rows.TransactionCTE("claim", rows.LockedRecord(orm.Lock(f.Records.Query())))
var _ = rows.CommonTable[f.Record](definition)
