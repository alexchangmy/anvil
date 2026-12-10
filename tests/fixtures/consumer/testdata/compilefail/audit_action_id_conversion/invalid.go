package invalid

import (
	"github.com/alexchangmy/anvil/audit"
)

type First struct{}
type Second struct{}

var _ = audit.ActionID[First](audit.ActionID[Second]{})
