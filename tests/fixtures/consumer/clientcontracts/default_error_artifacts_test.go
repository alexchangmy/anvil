package clientcontracts_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/alexchangmy/anvil/openapi"
	"github.com/alexchangmy/anvil/typescript"
)

// The pre-presentation fixture uses the current renderer. Pinning the ownership
// document fixes the exact names and hashes of every split output.
func TestPrePresentationDefaultArtifacts(t *testing.T) {
	for _, control := range []struct{ cohort, inline, ownership string }{
		{"client", "c502e9c4ffc1607e5b16f06aa4b20b97e029d67a490ca790d94d06072060d89d", "40b084b7fd23e1ef1b45b153050575f83d7fc29ee6cbd07d84c0e01fbba33120"},
		{"reporting", "2046c2a62ba3f3c5cdc36141dde991c7432ddc0d6aec673bd6d690699a76f1b3", "0da57f6e2eb79ae9282bb7de774f73e013b817fb754a10fe1b2ecc0501ae7469"},
	} {
		t.Run(control.cohort, func(t *testing.T) {
			source, surfaces := contractBaselineSource(t, control.cohort)
			inline, err := typescript.Render(source)
			if err != nil {
				t.Fatal(err)
			}
			if got := artifactHash(inline); got != control.inline {
				t.Fatalf("inline client changed: %s", got)
			}
			dir := t.TempDir()
			if _, err := typescript.Generate(t.Context(), source, typescript.Options{
				Dir: dir, Prefix: "contracts", Surfaces: surfaces, OpenAPI: openapi.Options{Title: "Consumer", APIVersion: "1"},
			}); err != nil {
				t.Fatal(err)
			}
			record := readArtifact(t, filepath.Join(dir, ".anvil-gen.json"))
			if got := artifactHash(record); got != control.ownership {
				t.Fatalf("ownership record changed: %s", got)
			}
			checkOwnershipHashes(t, dir, record)
			files, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			names := artifactNames(t, dir)
			for _, file := range files {
				// The publisher retains its advisory lock across publications.
				if file.Name() != ".anvil-generate.guard" && !slices.Contains(names, file.Name()) {
					t.Fatalf("unexpected unowned output %s", file.Name())
				}
			}
		})
	}
}
