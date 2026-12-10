package invalid

import (
	"github.com/alexchangmy/anvil/value"
)

func invalid() { _ = value.JSON[string](value.JSON[int]{}) }
