package invalid

import "github.com/alexchangmy/anvil/contract"

type First string
type Second string

var _ = contract.ScalarJSON[First](contract.Scalar[Second]{})
