// Package httpassets verifies framework-owned static assets and SPA assembly.
package httpassets

import (
	"context"
	"embed"
	"io"
	"io/fs"
	"log/slog"
	stdhttp "net/http"

	anvil "github.com/alexchangmy/anvil"
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

//go:embed public/*
var public embed.FS

// doc-example:begin asset-keys
var AssetsKey = foundation.NewKey[*anvilhttp.Assets]("consumer.web.assets")
var ServerKey = foundation.NewKey[*anvilhttp.Server]("consumer.web.server")

// doc-example:end asset-keys

func EmbeddedSource() (anvilhttp.AssetSource, error) {
	files, err := fs.Sub(public, "public")
	if err != nil {
		return anvilhttp.AssetSource{}, err
	}
	return anvilhttp.FilesystemAssets(files), nil
}

// Build declares source, routes and services; Anvil opens the directory at
// boot, serves and drains HTTP, then closes asset resources. No os.Root is
// opened or closed by this consumer. The same source can be embedded or local.
// doc-example:begin asset-lifecycle
func Build(ctx context.Context, source anvilhttp.AssetSource) (*foundation.App, error) {
	config := anvilhttp.DefaultServerConfig()
	config.Address = "127.0.0.1:0"
	return anvil.New(foundation.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))).Register(
		anvilhttp.AssetsModule("assets", AssetsKey, anvilhttp.DefaultAssetsConfig(source)),
		anvilhttp.Module("http", ServerKey, config, func(resolver foundation.Resolver) (stdhttp.Handler, error) {
			assets, err := foundation.Resolve(resolver, AssetsKey)
			if err != nil {
				return nil, err
			}
			mount := assets.Mount("web.assets", "/assets").WithNavigationFallback(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(stdhttp.StatusNotFound)
				if r.Method != stdhttp.MethodHead {
					if _, err := io.WriteString(w, "<main>Page not found</main>"); err != nil {
						return
					}
				}
			}))

			apiHealthRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "api.health", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/api/health"))
			health := anvilhttp.DefineEndpoint(apiHealthRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

			router, err := anvilhttp.NewRouter(mount.Register(), health.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
				return anvilhttp.NoContent{}, nil
			}))
			if err != nil {
				return nil, err
			}
			spa := anvilhttp.DefaultSPAConfig()
			spa.Exclude = []string{"/api", "/assets"}
			return router.WithSPA("web.spa", assets, spa)
		}),
	).Build(ctx)
}

// doc-example:end asset-lifecycle
