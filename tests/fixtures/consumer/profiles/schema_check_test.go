package profiles_test

import (
	"testing"

	"anvil.test/consumer/profiles"
	"github.com/alexchangmy/anvil/testkit/dbassert"
	pgtest "github.com/alexchangmy/anvil/testkit/postgres"
)

func TestProfileSchemaMatchesModels(t *testing.T) {
	db := pgtest.Isolate(t).Open(t)
	// A real application applies its migrations here.
	if _, err := db.Exec(t.Context(), "CREATE TABLE profiles(id uuid PRIMARY KEY, name text NOT NULL, deleted_at timestamptz)"); err != nil {
		t.Fatal(err)
	}
	// doc-example:begin schema-matches
	dbassert.SchemaMatches(t, t.Context(), db, profiles.Tables()...)
	// doc-example:end schema-matches
}
