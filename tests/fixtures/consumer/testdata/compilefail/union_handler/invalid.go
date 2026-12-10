package invalid

import (
	"anvil.test/consumer/unions"
	"context"
)

var _ = unions.Echo.Handle(func(context.Context, unions.EchoInput) (unions.PaymentRequest, error) {
	return unions.PaymentRequest{}, nil
})
