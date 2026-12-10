package httpquery

import (
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func trackingCodec(TrackingScalar contract.Scalar[TrackingCode]) anvilhttp.QueryCodec[TrackingCode] {
	// doc-example:begin tracking-url-codec
	codec := anvilhttp.DescribeURL(
		anvilhttp.TextQuery[TrackingCode, *TrackingCode](),
		TrackingScalar,
	)
	// doc-example:end tracking-url-codec
	return codec
}
