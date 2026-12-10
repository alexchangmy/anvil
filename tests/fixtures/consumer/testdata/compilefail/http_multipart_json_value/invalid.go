package invalid

import (
	"github.com/alexchangmy/anvil/contract"
	h "github.com/alexchangmy/anvil/http"
)

type Form struct{ Value int }

var _ = h.JSONPart[Form, string]("value", contract.JSON[string]{}, func(input *Form) *int { return &input.Value })
