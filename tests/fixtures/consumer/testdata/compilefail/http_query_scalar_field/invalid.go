package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type Input struct{ Page int }

var _ = anvilhttp.QueryParam[Input, string]("page", anvilhttp.StringQuery[string](), func(q *Input) *int { return &q.Page })
