package input_key_lookup_input

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models/mutators"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func invalid(db *database.DB) {
	_, _ = orm.Find(context.Background(), db, m.KeyRecords.Table, m.FreshID{})
}
