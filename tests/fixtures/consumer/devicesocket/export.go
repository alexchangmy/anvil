package devicesocket

import (
	"context"

	"github.com/alexchangmy/anvil/contract/manifest"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/openapi"
	"github.com/alexchangmy/anvil/typescript"
)

// Export builds the worker surface with its typed status operation. Both the
// complete client and the workers projection include the raw route inventory.
func Export(ctx context.Context, dir string) error {
	w := &Workers{failures: workerFailures()}
	reg, err := Registration(w, h.Use(h.SecurityHeaders(h.DefaultSecurityHeadersConfig())))
	if err != nil {
		return err
	}
	router, err := h.NewRouter(reg, w.challengeRoute(), statusRoute())
	if err != nil {
		return err
	}
	source, err := manifest.Build(ctx, manifest.Sources{HTTP: router})
	if err != nil {
		return err
	}
	_, err = typescript.Generate(ctx, source, typescript.Options{Dir: dir, Prefix: "worker", OpenAPI: openapi.Options{Title: "Workers", APIVersion: "1"}, Surfaces: []typescript.Surface{{Name: "workers", Routes: []h.RouteID{"workers"}}}})
	return err
}
