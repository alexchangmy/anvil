package country_status_contract

import (
	countries "github.com/alexchangmy/anvil/countries"
	orm "github.com/alexchangmy/anvil/database/orm"
)

var status orm.Enum[countries.Country, countries.Status]

func F(raw string) { _ = orm.Set(status, raw) }
