package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type input struct{ Size int }

var _ = anvilhttp.DefaultQueryParam[input, int]("size", anvilhttp.IntegerQuery[int](), "wrong", func(q *input) *int { return &q.Size })
