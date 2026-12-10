package invalid

import (
	"github.com/alexchangmy/anvil/validation"
)

type First struct{}
type Second struct{}

var condition validation.Rule[First]
var branch validation.Rule[Second]
var _ = validation.When(condition, branch)
