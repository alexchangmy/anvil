package compilefail

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/binarymodels"

var _ = orm.Set(binarymodels.Records.Body, binarymodels.Payload{1})
