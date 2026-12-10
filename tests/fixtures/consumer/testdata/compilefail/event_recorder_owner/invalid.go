package compilefail

import (
	"anvil.test/consumer/eventqueries"
	"github.com/alexchangmy/anvil/testkit/events"
)

func invalid() {
	recorder, _ := events.New[string](1)
	_, _ = eventqueries.Created.Declare(recorder.Listener("recorder"))
}
