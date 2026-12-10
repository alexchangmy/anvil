package clientcontracts

import (
	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/typescript"
	"github.com/alexchangmy/anvil/websocket"
)

// doc-example:begin portal-surfaces
var PortalSurfaces = []typescript.Surface{
	{Name: "browser", Routes: []anvilhttp.RouteID{"browser"}, Auth: &typescript.SurfaceAuth{Guard: "browser_accounts", Login: "browser.login", Refresh: "browser.refresh", Logout: "browser.logout", Profile: "browser.profile", Identifier: "login_id"}},
	{Name: "members", Paths: []string{"/members"}},
	{Name: "live", Routes: []anvilhttp.RouteID{"account.show"}, Channels: []websocket.ChannelID{"updates"}, Guards: []auth.GuardName{"client_accounts"}},
}

// doc-example:end portal-surfaces
