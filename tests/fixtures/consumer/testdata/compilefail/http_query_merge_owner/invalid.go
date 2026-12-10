package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type first struct{}
type second struct{}

var _ = anvilhttp.MergeQueries[first](anvilhttp.DefineQuery[first](), anvilhttp.DefineQuery[second]())
