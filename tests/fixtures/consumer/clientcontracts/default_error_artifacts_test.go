package clientcontracts_test

import (
	"testing"

	"github.com/alexchangmy/anvil/typescript"
)

// Pins the single-file client of an application without error presentations.
func TestDefaultInlineClientBytes(t *testing.T) {
	for _, control := range []struct{ cohort, inline string }{
		{"client", "c502e9c4ffc1607e5b16f06aa4b20b97e029d67a490ca790d94d06072060d89d"},
		{"reporting", "2046c2a62ba3f3c5cdc36141dde991c7432ddc0d6aec673bd6d690699a76f1b3"},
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
