package scalarqueries_test

import (
	"testing"

	"anvil.test/consumer/scalarqueries"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestComputedTextRowGuide(t *testing.T) {
	if _, err := rows.CompileRead(rows.Read(rows.FromModel(scalarqueries.NoteSearch("AL")))); err != nil {
		t.Fatal(err)
	}
}
