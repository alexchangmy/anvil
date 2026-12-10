package invalid

import (
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.FileMaxSize[string](10)
