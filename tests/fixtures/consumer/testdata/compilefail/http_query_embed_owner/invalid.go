package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type inner struct{}
type outer struct{ Value inner }
type other struct{ Value inner }

var _ = anvilhttp.EmbedQuery[outer, inner](anvilhttp.DefineQuery[inner](), func(q *other) *inner { return &q.Value })
