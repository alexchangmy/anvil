package invalid

import "github.com/alexchangmy/anvil/database/orm"
import "anvil.test/consumer/softqueries"

var _ string = orm.Changes[softqueries.Member]{}.Operation()
