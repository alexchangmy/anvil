package compilefail

import (
	"anvil.test/consumer/background"
	"github.com/alexchangmy/anvil/jobs"
)

func invalid() {
	_ = jobs.ID[background.Welcome](jobs.ID[background.RemoveExport]{})
}
