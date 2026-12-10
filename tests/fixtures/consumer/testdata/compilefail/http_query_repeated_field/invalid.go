package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type Input struct{ Values []string }

var _ = anvilhttp.RepeatedQueryParam[Input, int, []int]("value", anvilhttp.IntegerQuery[int](), func(q *Input) *[]string { return &q.Values })
