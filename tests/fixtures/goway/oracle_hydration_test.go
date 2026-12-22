package goway_test

import (
	"fmt"
	"github.com/alexchangmy/anvil/tests/oracle"
)

func (g *goldenCapture) showHydrated(v any) {
	fmt.Fprintln(&g.output, oracleSnapshot([]any{oracle.ModelSnapshot(v)}))
}
func oracleSnapshot(v any) string { return oracle.Snapshot(v) }
