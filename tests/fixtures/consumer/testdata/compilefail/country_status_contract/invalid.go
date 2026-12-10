package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"github.com/alexchangmy/anvil/countries"
)

func invalid(raw string) { _ = orm.Set(countries.Countries.Status, raw) }
