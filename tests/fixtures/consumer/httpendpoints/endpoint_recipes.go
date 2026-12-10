package httpendpoints

import (
	"context"

	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	"anvil.test/consumer/models"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin client-parameters-input
// ClientParameters combines URL search with application headers.
type ClientParameters struct {
	Search  string
	Version string
	Device  value.Optional[string]
}

// doc-example:end client-parameters-input

// doc-example:begin http-endpoints-2
func clientParameters() anvilhttp.Query[ClientParameters] {
	parameters := anvilhttp.DefineQuery(
		anvilhttp.QueryParam("search", anvilhttp.StringQuery[string](), func(q *ClientParameters) *string { return &q.Search }),
		anvilhttp.HeaderParam("X-App-Version", anvilhttp.StringQuery[string](), func(q *ClientParameters) *string { return &q.Version }),
		anvilhttp.OptionalHeaderParam("X-Device-ID", anvilhttp.StringQuery[string](), func(q *ClientParameters) *value.Optional[string] { return &q.Device }),
	)

	return parameters
}

// doc-example:end http-endpoints-2

// doc-example:begin member-upsert-contracts

// Member carries the display name submitted to the upsert endpoint.
//
//anvil:dto http=body
type Member struct {
	Name string `json:"name"`
}

// Request keeps the upsert body concrete through the handler.
type Request = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, Member]

// MemberStore reports whether an upsert inserted a new member.
type MemberStore interface {
	Upsert(context.Context, Member) (Member, bool, error)
}

// doc-example:end member-upsert-contracts

func registerUpsert(route anvilhttp.Route[anvilhttp.NoPath], members MemberStore) anvilhttp.RouteRegistration {
	// doc-example:begin http-endpoints-3
	var Upsert = anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), MemberBody(), anvilhttp.JSONResponses(MemberJSON(), 200, 201))
	registration := Upsert.Handle(func(ctx context.Context, in Request) (anvilhttp.Statused[Member], error) {
		member, created, err := members.Upsert(ctx, in.Body)
		if created {
			return anvilhttp.Statused[Member]{Status: 201, Value: member}, err
		}
		return anvilhttp.Statused[Member]{Value: member}, err
	})
	// doc-example:end http-endpoints-3
	return registration
}

type UserPath = httpkernel.UserPath
type NearbyInput = httpquery.NearbyInput
type UpdateUser = httpdto.UpdateUser
type UserResponse = httpdto.UserResponse

func updateURL(ctx context.Context, Update anvilhttp.Endpoint[UserPath, NearbyInput, UpdateUser, UserResponse], path UserPath, query NearbyInput) (string, error) {
	// doc-example:begin http-endpoints-4
	scoped := anvilhttp.ConfigureEndpoint(Update, anvilhttp.Within(anvilhttp.DefineScope("/api", "api")))
	return scoped.URL(ctx, path, query)
	// doc-example:end http-endpoints-4
}

// doc-example:begin order-location-contracts
// OrderReply carries the created resource identity.
type OrderReply struct{ ID model.ID[models.Order] }

// OrderPath binds the order identity used in a Location URL.
type OrderPath struct{ Order model.ID[models.Order] }

// doc-example:end order-location-contracts

func withLocation(endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, OrderReply], ShowOrder anvilhttp.Route[OrderPath]) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, OrderReply] {
	// doc-example:begin http-endpoints-5
	created := anvilhttp.EndpointHeaders(endpoint, func(_ context.Context, order OrderReply) ([]anvilhttp.ResponseHeader, error) {
		location, err := anvilhttp.RouteLocation(ShowOrder, OrderPath{Order: order.ID})
		return []anvilhttp.ResponseHeader{location}, err
	})
	// doc-example:end http-endpoints-5
	return created
}
