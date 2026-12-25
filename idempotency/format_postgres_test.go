package idempotency

import (
	"testing"

	"github.com/alexchangmy/anvil/database"
)

// A client repeats a request with the key of the first one, also after an upgrade.
// When the namespace, scope or key digest changes, the record is not found and the
// operation runs again. When the fingerprint or the result hash changes, the
// repeated request is refused.
func TestStoredRecordsKeepTheirDigests(t *testing.T) {
	scope, db := testDatabase(t)
	operation := testOperation(t, testStore(t, db, scope.Schema(), nil), "submit")
	if _, err := operation.Run(t.Context(), testScope(t, "caller"), testKey(t, "stored-format-key-0001"), testInput{"one"}, effect); err != nil {
		t.Fatal(err)
	}
	var got [5]string
	if err := database.ScanOne(t.Context(), db, `SELECT namespace, scope_digest, key_digest, fingerprint, result_hash FROM anvil_idempotency`, nil, &got[0], &got[1], &got[2], &got[3], &got[4]); err != nil {
		t.Fatal(err)
	}
	for i, want := range [5]string{
		"8541b8d4479ac6c3c39ad651bc3d250b6b04aa4eb22020e3897aca791f1a680f",
		"7d131e021d89346dbae0afe294ca06f6b7452c66c5909b2882069ad17bdb2c74",
		"e7a51efea50eae6289143fb49a0ba847144ddcdbb1c606c49079b6c127758e0c",
		"276d66219193e74390d4d5c6f031424d5e19d53ea1967453b5271a7b21eadaa3",
		"9f593e5d9661249e118f919926168d14347c8b382a2fd62dca1aab279e471c11",
	} {
		if got[i] != want {
			t.Errorf("digest %d of a stored record changed: %s", i, got[i])
		}
	}
}
