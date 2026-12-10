package invalid

import (
	"time"

	"github.com/alexchangmy/anvil/database"
)

var _ = database.WithClock(time.Time{})
