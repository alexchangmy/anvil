package file_test

import (
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/cache/file"
	"github.com/alexchangmy/anvil/internal/cachetest"
	"github.com/alexchangmy/anvil/testkit"
	"testing"
	"time"
)

func TestContendedExpiryUsesCurrentTime(t *testing.T) {
	cachetest.RunContendedExpiry(t, func(t *testing.T) (cachetest.AtomicExpiryBackend, *testkit.Clock, cache.EntryKey) {
		source := testkit.NewClock(time.Now())
		config := file.DefaultConfig(t.TempDir())
		config.Clock = source
		return open(t, config), source, key(t, "contended")
	})
}
