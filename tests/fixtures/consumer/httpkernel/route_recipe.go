package httpkernel

import (
	"anvil.test/consumer/mutatorqueries"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

// Member reuses the fixture model identity.
type Member = mutatorqueries.Member

// doc-example:begin member-url-path
// MemberPath binds the URL segment to the concrete member key.
type MemberPath struct {
	Member model.ID[Member]
}

// doc-example:end member-url-path

func memberURL(member Member) (string, error) {
	// doc-example:begin http-routing-1
	MemberShow := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{
			ID:     "members.show",
			Method: anvilhttp.GET,
			Access: anvilhttp.Public,
		},
		anvilhttp.DefinePath("/members/{member}",
			anvilhttp.Param("member", anvilhttp.ModelIDPath[Member](),
				func(path *MemberPath) *model.ID[Member] { return &path.Member }),
		),
	)
	MemberShow = anvilhttp.ConfigureRoute(MemberShow, anvilhttp.Within(anvilhttp.DefineScope("/api", "api")))

	// The URL is /api/members/<member UUID>.
	return anvilhttp.RouteURL(MemberShow, MemberPath{Member: member.ID})
	// doc-example:end http-routing-1
}
