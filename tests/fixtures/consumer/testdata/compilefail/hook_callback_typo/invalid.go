package invalid

import "github.com/alexchangmy/anvil/database/orm"
import "anvil.test/consumer/hookqueries"

var _ = orm.Hooks[hookqueries.Member]{Creatng: nil}
