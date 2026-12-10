package clientcontracts

import (
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// SearchPresentation demonstrates a typed, manually composed binding using the
// same metadata owner as generated client tags. It performs no request I/O.
// doc-example:begin parameter-presentation
func SearchPresentation() anvilhttp.QueryParameter[Member] {
	parameter := anvilhttp.QueryParam("display", anvilhttp.StringQuery[string](), func(member *Member) *string { return &member.Display })
	return parameter.WithPresentation(contract.Presentation{Kind: contract.TextPresentation, LabelKey: "fields.display"})
}

// doc-example:end parameter-presentation
