package invalid

import (
	"github.com/alexchangmy/anvil/validation"
)

var text string
var _ = validation.OneOf[int](text)
