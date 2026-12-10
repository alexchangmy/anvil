package input_text_number

import orm "github.com/alexchangmy/anvil/database/orm"

import m "anvil.test/goway/models/mutators"

var _ = orm.Eq(m.Members.Email, 1)
