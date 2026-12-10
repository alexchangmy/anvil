package integrations_test

import (
	"github.com/alexchangmy/anvil/tests/oracle"
	"os"
	"testing"
)

var frozenOracle = oracle.NewReplay("goway/integrations")

func TestMain(m *testing.M) { os.Exit(frozenOracle.Main(m)) }
func oracleMatch(t *testing.T, site, current string) bool {
	t.Helper()
	return frozenOracle.Match(t, site, current)
}
