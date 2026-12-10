package invalid

import (
	"github.com/alexchangmy/anvil/application"
	h "github.com/alexchangmy/anvil/http"
)

func wrong(builder *application.Builder) {
	builder.Fallback(func(application.Services) ([]h.RouteRegistration, error) { return nil, nil })
}
