package compilefail

import (
	"github.com/alexchangmy/anvil/enum"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

type First string
type Second string

func (v First) MarshalText() ([]byte, error)     { return []byte(v), nil }
func (v *First) UnmarshalText(data []byte) error { *v = First(data); return nil }

var _ = anvilhttp.EnumPath[First, *First](enum.Describe("app", "Second", enum.Case[Second]{Name: "Ready", Value: "ready"}))
