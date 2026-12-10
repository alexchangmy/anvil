package json_value_conversion

import (
	value "github.com/alexchangmy/anvil/value"
)

var _ = value.JSON[string](value.JSON[int]{})
