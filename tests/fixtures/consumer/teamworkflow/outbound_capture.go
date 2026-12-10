package teamworkflow

import (
	"context"
	"net/url"

	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/httpclient"
	outboundcapture "github.com/alexchangmy/anvil/httpclient/capture"
)

// OutboundCaptureRoutes mounts the framework's outbound call viewer behind the
// same developer gate as the webhook viewer.
// doc-example:begin outbound-capture-routes
func OutboundCaptureRoutes(captures *outboundcapture.Store, binding anvilhttp.GuardBinding[Actor], viewCaptures auth.Permission[Actor]) ([]anvilhttp.RouteRegistration, error) {
	return outboundcapture.Routes(anvilhttp.DefineScope("/developer", "developer"), captures, binding, anvilhttp.AllOf(anvilhttp.Permissions(viewCaptures)))
}

// doc-example:end outbound-capture-routes

// SendCode texts a one-time code. The code is secret by meaning rather than
// by field name, so the capture row keeps the call but not its bodies.
// doc-example:begin outbound-capture-decline
func SendCode(ctx context.Context, sms *httpclient.Client, to, code string) error {
	request := sms.Post("/messages").Form(url.Values{"To": {to}, "Body": {code}}).WithoutBodyCapture()
	response, err := sms.Do(ctx, request)
	if err != nil {
		return err
	}
	return response.EnsureSuccess()
}

// doc-example:end outbound-capture-decline
