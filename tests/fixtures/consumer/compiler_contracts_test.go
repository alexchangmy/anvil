//go:build !race

package consumer_test

import (
	"testing"

	"github.com/alexchangmy/anvil/testkit"
)

func TestInvalidPublicContractsFailCompilation(t *testing.T) {
	testkit.TrackExternalInputs(t)
	t.Parallel()
	checkCompilerCases(t, compilerCases(), runCompilerBatches)
}
