package invalid

import (
	"anvil.test/consumer/background"
	"github.com/alexchangmy/anvil/jobs"
)

var foreign jobs.UniqueKey[background.RemoveExport]
var _ = jobs.Unique[background.Welcome]{Key: foreign}
