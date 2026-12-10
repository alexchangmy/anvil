package httpquery

import (
	"reflect"
	"strings"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin tracking-scalar
// TrackingCode is an application-owned text protocol. The scalar declaration
// describes its wire value; the methods own its domain representation checks.
type TrackingCode string

func (v TrackingCode) MarshalText() ([]byte, error) {
	if !strings.HasPrefix(string(v), "track_") {
		return nil, fault.New(fault.Invalid, "invalid tracking code")
	}
	return []byte(v), nil
}
func (v *TrackingCode) UnmarshalText(data []byte) error {
	candidate := TrackingCode(data)
	if _, err := candidate.MarshalText(); err != nil {
		return err
	}
	*v = candidate
	return nil
}

var trackingType = reflect.TypeFor[TrackingCode]()

var TrackingScalar = contract.DefineScalar[TrackingCode](contract.Type{
	ID: contract.TypeID(trackingType.PkgPath() + "." + trackingType.Name()), Kind: contract.StringKind,
})

// doc-example:end tracking-scalar

type TrackingInput struct{ Code value.Optional[TrackingCode] }

func TrackingParameters() anvilhttp.Query[TrackingInput] {
	codec := anvilhttp.DescribeURL(anvilhttp.TextQuery[TrackingCode, *TrackingCode](), TrackingScalar)
	return anvilhttp.DefineQuery(anvilhttp.OptionalQueryParam("tracking", codec, func(input *TrackingInput) *value.Optional[TrackingCode] { return &input.Code }))
}

func TrackingDescription() (contract.Type, error) { return TrackingScalar.Description() }
