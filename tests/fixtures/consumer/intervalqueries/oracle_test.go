package intervalqueries

import (
	"github.com/alexchangmy/anvil/tests/oracle"
	"os"
	"testing"
)

var frozenOracle = oracle.NewReplay("consumer/intervalqueries")

func TestMain(m *testing.M) { os.Exit(frozenOracle.Main(m)) }
func oracleEqual(t *testing.T, site, current string) bool {
	t.Helper()
	return frozenOracle.Equal(t, site, current)
}
