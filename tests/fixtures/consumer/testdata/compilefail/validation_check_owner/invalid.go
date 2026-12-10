package invalid

import (
	"anvil.test/consumer/validationinput"
	"context"
	"github.com/alexchangmy/anvil/validation"
)

type Other struct {
	Name string
	Age  uint16
}

var _ = validation.Check(validationinput.Rules, context.Background(), Other{}, validation.DefaultLimits())
