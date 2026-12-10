package teamworkflow

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/webhook/capture"
)

// doc-example:begin webhook-capture-permission
// ReadCaptures is the application's developer gate: only the developer actor may
// read captured webhook payloads.
var ReadCaptures = auth.DefinePermission("workflow.captures.read", func(_ context.Context, actor Actor) (bool, error) {
	return actor.ID == 1, nil
})

// doc-example:end webhook-capture-permission

// Webhooks captures gateway callbacks except the credential-bearing auth subtree.
// doc-example:begin webhook-capture-declaration
func Webhooks() ([]anvilhttp.CaptureDeclaration, error) {
	prefix, err := anvilhttp.ParsePathPrefix("/wh")
	if err != nil {
		return nil, err
	}
	auth, err := anvilhttp.ParsePathPrefix("/wh/stream-auth")
	if err != nil {
		return nil, err
	}
	return []anvilhttp.CaptureDeclaration{
		anvilhttp.CapturePrefix(prefix),
		anvilhttp.CapturePrefix(auth, anvilhttp.ExcludeFromCapture()),
	}, nil
}

// doc-example:end webhook-capture-declaration

// doc-example:begin webhook-capture-routes
func CaptureRoutes(captures *capture.Store, binding anvilhttp.GuardBinding[Actor]) ([]anvilhttp.RouteRegistration, error) {
	return capture.Routes(anvilhttp.DefineScope("/developer", "developer"), captures, binding, anvilhttp.AllOf(anvilhttp.Permissions(ReadCaptures)))
}

// doc-example:end webhook-capture-routes
