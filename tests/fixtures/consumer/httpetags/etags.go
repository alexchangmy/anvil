// Package httpetags verifies automatic validators around a typed consumer endpoint.
package httpetags

import (
	"context"
	stdhttp "net/http"

	"anvil.test/consumer/httppagination"
	"anvil.test/consumer/mutatorqueries"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type MemberPath struct {
	Member model.ID[mutatorqueries.Member]
}
type Request = anvilhttp.Input[MemberPath, anvilhttp.NoQuery, anvilhttp.NoBody]

var Show = func() anvilhttp.Endpoint[MemberPath, anvilhttp.NoQuery, anvilhttp.NoBody, httppagination.MemberResponse] {
	etagMembersShowRoute := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{ID: "etag.members.show", Method: anvilhttp.GET, Access: anvilhttp.Public},
		anvilhttp.DefinePath("/members/{member}", anvilhttp.Param("member",
			anvilhttp.ModelIDPath[mutatorqueries.Member](),
			func(p *MemberPath) *model.ID[mutatorqueries.Member] { return &p.Member })),
	)
	return anvilhttp.DefineEndpoint(
		etagMembersShowRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(),
		httppagination.MemberResponseResponse(200),
	)
}()

type Directory interface {
	Find(context.Context, model.ID[mutatorqueries.Member]) (mutatorqueries.Member, error)
}

// Handler reuses the existing typed DTO presenter, including its explicit getter
// choices. Anvil owns body hashing, request conditions and writer capabilities.
func Handler(directory Directory) (stdhttp.Handler, error) {
	router, err := anvilhttp.NewRouter(Show.Handle(func(ctx context.Context, in Request) (httppagination.MemberResponse, error) {
		member, err := directory.Find(ctx, in.Path.Member)
		if err != nil {
			return httppagination.MemberResponse{}, err
		}
		return httppagination.PresentMember(member)
	}))
	if err != nil {
		return nil, err
	}
	config := anvilhttp.DefaultETagConfig()
	return anvilhttp.ApplyMiddleware(router, anvilhttp.ETags(config))
}
