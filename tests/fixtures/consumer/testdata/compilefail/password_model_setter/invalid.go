package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/passwords"

func bad() { _ = orm.Set(passwords.AccountRecords.Digest, "plaintext") }
