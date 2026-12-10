package invalid

import "github.com/alexchangmy/anvil/database/orm"
import "anvil.test/consumer/retrievalqueries"

var _ = orm.RetrievalHooks[retrievalqueries.Member]{Retreived: nil}
