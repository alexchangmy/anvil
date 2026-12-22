package clientcontracts_test

import (
	"testing"

	"github.com/alexchangmy/anvil/typescript"
)

// Pins the single-file client of an application without error presentations.
func TestDefaultInlineClientBytes(t *testing.T) {
	for _, control := range []struct{ cohort, inline string }{
		{"client", "3bd836d217c5dc86af25af33c5aa9bac375580ff86d944616feb14dc713ed09b"},
		{"reporting", "e37e2e157ad82250f704ad16aa950b9bafc12e62c60d36b3cddbb17658027d34"},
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
