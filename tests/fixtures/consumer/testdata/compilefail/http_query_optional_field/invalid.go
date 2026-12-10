package invalid

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

type Input struct{ Page value.Optional[int] }

var _ = anvilhttp.OptionalQueryParam[Input, string]("page", anvilhttp.StringQuery[string](), func(q *Input) *value.Optional[int] { return &q.Page })
