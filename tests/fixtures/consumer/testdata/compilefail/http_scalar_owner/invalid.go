package compilefail

import (
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var _ = anvilhttp.DescribeURL[string](
	anvilhttp.StringQuery[string](),
	contract.DefineScalar[int](contract.Type{ID: "count", Kind: contract.IntegerKind, Signed: true}),
)
