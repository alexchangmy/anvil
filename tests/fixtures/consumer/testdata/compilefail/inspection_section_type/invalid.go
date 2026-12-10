package compilefail

import (
	"github.com/alexchangmy/anvil/inspection"
)

func invalid(section string) { _ = inspection.Arguments{Section: section} }
