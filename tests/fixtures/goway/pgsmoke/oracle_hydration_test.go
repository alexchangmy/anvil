package pgsmoke_test

import (
	"github.com/alexchangmy/anvil/tests/oracle"
	"testing"
)

// Frozen legacy hydration remains independent of generated models.
func TestMutatorHydrationParity(t *testing.T) {
	_, current, _ := insertMutatorFixture(t)
	if !oracleEqual(t, "goway/pgsmoke/mutators/hydration", oracle.Snapshot(current.Email)) {
		t.Fatal("frozen legacy comparison differs")
	}

}
