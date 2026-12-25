package clientcontracts_test

import (
	"testing"

	"github.com/alexchangmy/anvil/typescript"
)

// Pins the single-file client of an application without error presentations.
func TestDefaultInlineClientBytes(t *testing.T) {
	for _, control := range []struct{ cohort, inline string }{
		{"client", "ef4db61c61dc3755693f8e41ee4721c2575836e4097f13bd3dc229946dd18a9b"},
		{"reporting", "840bdb262a301c85b68c3f5ee2382d73a342e246322336c2e5fdce1a5b1895c2"},
	} {
		t.Run(control.cohort, func(t *testing.T) {
			source, _ := contractBaselineSource(t, control.cohort)
			inline, err := typescript.Render(source)
			if err != nil {
				t.Fatal(err)
			}
			if got := artifactHash(inline); got != control.inline {
				t.Fatalf("inline client changed: %s", got)
			}
		})
	}
}
