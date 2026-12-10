package compilefail

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/binarymodels"

var _ = orm.Eq(binarymodels.Records.Body, "text")
