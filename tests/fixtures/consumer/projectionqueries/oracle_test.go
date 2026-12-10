package projectionqueries_test

import (
	"github.com/alexchangmy/anvil/tests/oracle"
	"os"
	"testing"
)

var frozenOracle = oracle.NewReplay("consumer/projectionqueries")

func TestMain(m *testing.M) { os.Exit(frozenOracle.Main(m)) }
func oracleEqual(t *testing.T, site, current string) bool {
	t.Helper()
	return frozenOracle.Equal(t, site, current)
}
