package datatable

import (
	"github.com/alexchangmy/anvil/tests/oracle"
	"os"
	"testing"
)

var frameworkOracle = oracle.NewReplayAt("datatable", "../tests/oracle/testdata/stage8d")

func TestMain(m *testing.M) { os.Exit(frameworkOracle.Main(m)) }
func frozenMatch(t *testing.T, site string, current any) {
	t.Helper()
	if !frameworkOracle.Match(t, site, oracle.Snapshot(current)) {
		t.Fatal("legacy observation changed")
	}
}
