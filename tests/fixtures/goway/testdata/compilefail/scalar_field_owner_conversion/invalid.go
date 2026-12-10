package scalar_field_owner_conversion

import (
	orm "github.com/alexchangmy/anvil/database/orm"
)

type First struct{}
type Second struct{}

var _ = orm.Column[Second, string](orm.Column[First, string]{})
