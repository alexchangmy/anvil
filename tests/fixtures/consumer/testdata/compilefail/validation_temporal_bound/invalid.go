package invalid

import (
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Before[temporal.Date](temporal.DateTime{})
