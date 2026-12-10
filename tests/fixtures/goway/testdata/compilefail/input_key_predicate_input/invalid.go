package input_key_predicate_input

import orm "github.com/alexchangmy/anvil/database/orm"

import m "anvil.test/goway/models/mutators"

var _ = orm.Eq(m.KeyRecords.ID, m.FreshID{})
