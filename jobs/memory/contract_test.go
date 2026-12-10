package memory_test

import (
	"testing"
	"time"

	"github.com/alexchangmy/anvil/internal/jobtest"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/jobs/memory"
)

func TestSharedJobContract(t *testing.T) {
	jobtest.Run(t, func(t *testing.T, maxRetained int) jobtest.Fixture {
		config := memory.DefaultConfig()
		config.MaxRetained = maxRetained
		f := setupWithConfig(t, 5, config)
		return jobtest.Fixture{Backend: f.backend, Key: f.key, Advance: f.clock.Advance, Expire: func(jobs.Reservation) { f.clock.Advance(time.Minute) }}
	})
}
