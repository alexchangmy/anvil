package compilefail

import (
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/schedule"
	"time"
)

func invalid(id jobs.Name, handler schedule.Handler) {
	_, _ = schedule.Every(id, time.Minute, handler)
}
