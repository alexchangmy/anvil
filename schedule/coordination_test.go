package schedule_test

import (
	"testing"
	"testing/synctest"

	"github.com/alexchangmy/anvil/internal/scheduletest"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/lease/memory"
)

func TestSharedSchedulerCoordination(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		backend, err := memory.New(128)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { backend.Close() })
		scheduletest.Run(t, backend, keyspace.Namespace{Application: "schedule", Environment: "test"}, nil)
	})
}
