package redis

import (
	"github.com/alexchangmy/anvil/internal/errorgraphtest"
	"testing"
)

func TestDriverClassificationContainsRetainedMethods(t *testing.T) {
	for _, mode := range []string{"cycle", "panic", "goexit"} {
		cause := &errorgraphtest.Error{Mode: mode}
		if err := classify(t.Context(), cause); err == nil || cause.Formatted.Load() != 0 || cause.Visits.Load() > 512 {
			t.Fatal("Redis classifier escaped error bounds")
		}
	}
}
