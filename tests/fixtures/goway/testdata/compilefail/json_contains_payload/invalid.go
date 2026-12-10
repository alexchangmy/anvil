package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/value"
)

func invalid() { _ = orm.ContainsDocument(jsonpaths.Documents.Settings, value.JSON[[]string]{}) }
