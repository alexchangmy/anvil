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
		{"client", "169eec3ca9bd918609f55019d2350554bf2c3c6119293e4b0cfec5e5e5bbac9e", "f3809e638cecb12e7f0d4194ba800a0f447d982a203d769dae53ec2a92f3d4a3"},
		{"reporting", "942967f6f938d7c39ea39c29749a66638420bc10fc1e7f24d24d6bdea14ca6e4", "232263f874279ed5e9ee84b00a81bfce9a35702716d1d4dd84c2283f14a7f2f7"},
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
