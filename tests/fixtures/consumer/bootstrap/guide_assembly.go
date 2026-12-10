package bootstrap

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// doc-example:begin profile-handler-contract
// ProfileInput combines the route, query and body types of the profile endpoint.
type ProfileInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]
type profileService interface {
	Profile(context.Context, Member, ProfileInput) (Profile, error)
}

// doc-example:end profile-handler-contract

func guardedProfile(ctx context.Context, cookieAuthentication *anvilhttp.Authentication, memberGuard auth.Guard[Member], profileEndpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, Profile], service profileService) (anvilhttp.RouteRegistration, error) {
	// doc-example:begin application-bootstrap-3
	members, err := anvilhttp.BindGuard(cookieAuthentication, memberGuard)
	if err != nil {
		return anvilhttp.RouteRegistration{}, err
	}
	route := anvilhttp.Authenticated(profileEndpoint, members, members.AnyActor()).Handle(
		func(ctx context.Context, actor Member, input ProfileInput) (Profile, error) {
			return service.Profile(ctx, actor, input)
		},
	)
	// doc-example:end application-bootstrap-3
	return route, nil
}
