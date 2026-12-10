package compilefail

import "github.com/alexchangmy/anvil/contract"

var _ = contract.Scalar[int](contract.DefineScalar[string](contract.Type{ID: "code", Kind: contract.StringKind}))
