package clientcontracts_test

import (
	"testing"

	"github.com/alexchangmy/anvil/typescript"
)

// Pins the single-file client of an application without error presentations.
func TestDefaultInlineClientBytes(t *testing.T) {
	for _, control := range []struct{ cohort, inline string }{
		{"client", "2efbec8fbccf6d80dae94c152dafd2c57def895610595c2e8a8343f269712f27"},
		{"reporting", "68d7d194a3078cd459c93a234bfe891acadd7dd1abd2f8d7456069bc7d1a4648"},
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
