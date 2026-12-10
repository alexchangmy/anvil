package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type Code string

func (Code) MarshalText() ([]byte, error) { return nil, nil }
func (*Code) UnmarshalText([]byte) error  { return nil }

var _ = anvilhttp.TextPath[Code, Code]()
