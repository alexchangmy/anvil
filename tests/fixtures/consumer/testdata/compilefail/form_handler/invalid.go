package invalid

import (
	"anvil.test/consumer/requestflow"
	"context"
)

var _ = requestflow.Submit.Handle(func(context.Context, requestflow.Request) (requestflow.Submission, error) {
	return requestflow.Submission{}, nil
})
