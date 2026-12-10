package relation

import (
	"github.com/alexchangmy/anvil/internal/sqlowner"
	"testing"
)

func TestOwnedCollectionsRejectZeroCapability(t *testing.T) {
	var zero sqlowner.CollectionSeal
	if AnvilCollection(zero, []int{1}).IsLoaded() {
		t.Fatal("zero seal adopted a slice")
	}
	if AnvilLinked(zero, []Link[int, int]{{Model: 1, Pivot: 2}}).IsLoaded() {
		t.Fatal("zero seal adopted links")
	}
	if !AnvilCollection(sqlowner.Collections(), []int{1}).IsLoaded() {
		t.Fatal("issued seal rejected")
	}
}
