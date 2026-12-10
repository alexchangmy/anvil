// Package spaportals verifies SPA fallbacks declared through application.New:
// browser portals on distinct prefixes beside a root public asset mount, a more
// specific hashed-bundle mount with immutable caching and typed API routes.
package spaportals

import (
	"context"
	"embed"
	"io/fs"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

//go:embed web
var web embed.FS

var (
	PublicKey   = foundation.NewKey[*anvilhttp.Assets]("consumer.portals.public")
	AdminKey    = foundation.NewKey[*anvilhttp.Assets]("consumer.portals.admin")
	BundlesKey  = foundation.NewKey[*anvilhttp.Assets]("consumer.portals.admin_bundles")
	MerchantKey = foundation.NewKey[*anvilhttp.Assets]("consumer.portals.merchant")
	HomeKey     = foundation.NewKey[*anvilhttp.Assets]("consumer.portals.home")
)

// ImmutableCache is the policy of content-hashed bundles; SPA entries keep
// SPAConfig.CacheControl (no-cache) independently of it.
const ImmutableCache anvilhttp.HeaderValue = "public, max-age=31536000, immutable"

func assets(name foundation.ProviderID, key foundation.Key[*anvilhttp.Assets], dir string, cache anvilhttp.HeaderValue) (foundation.Provider, error) {
	files, err := fs.Sub(web, "web/"+dir)
	if err != nil {
		return nil, err
	}
	config := anvilhttp.DefaultAssetsConfig(anvilhttp.FilesystemAssets(files))
	if cache != "" {
		config.CacheControl = cache
	}
	return anvilhttp.AssetsModule(name, key, config), nil
}

// Build assembles the portals with application.New. With home, a portal at "/"
// sits beside the root public mount: the mount serves its own files and the
// home portal answers the mount's misses.
func Build(ctx context.Context, settings application.Settings, home bool, options ...application.Option) (*application.App, error) {
	builder, err := New(settings, options...)
	if err != nil {
		return nil, err
	}
	return Declare(builder, home).Build(ctx)
}

// New registers the portal assets and ordinary routes, without SPAs.
func New(settings application.Settings, options ...application.Option) (*application.Builder, error) {
	builder := application.New(settings, options...)
	for _, module := range []struct {
		name  foundation.ProviderID
		key   foundation.Key[*anvilhttp.Assets]
		dir   string
		cache anvilhttp.HeaderValue
	}{
		{"portals.public", PublicKey, "public", ""},
		{"portals.admin", AdminKey, "admin", ""},
		{"portals.admin_bundles", BundlesKey, "admin/assets", ImmutableCache},
		{"portals.merchant", MerchantKey, "merchant", ""},
		{"portals.home", HomeKey, "home", ""},
	} {
		provider, err := assets(module.name, module.key, module.dir, module.cache)
		if err != nil {
			return nil, err
		}
		builder.Register(provider)
	}
	return builder.HTTP(Routes).Fallback(PublicFallback), nil
}

// Declare adds the portal SPAs. The admin portal excludes its API namespace.
func Declare(builder *application.Builder, home bool) *application.Builder {
	admin := anvilhttp.DefaultSPAConfig()
	admin.Prefix, admin.Exclude = "/admin", []string{"/admin/api"}
	merchant := anvilhttp.DefaultSPAConfig()
	merchant.Prefix = "/merchant"
	builder.SPA("portals.admin", AdminKey, admin).SPA("portals.merchant", MerchantKey, merchant)
	if home {
		builder.SPA("portals.home", HomeKey, anvilhttp.DefaultSPAConfig())
	}
	return builder
}

// Routes declares the ordinary routes: the admin
// portal's hashed bundles and a typed API route inside the admin prefix.
func Routes(services application.Services) ([]anvilhttp.RouteRegistration, error) {
	bundles, err := application.Resolve(services, BundlesKey)
	if err != nil {
		return nil, err
	}

	adminSessionRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "admin.session", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/admin/api/session"))
	session := anvilhttp.DefineEndpoint(
		adminSessionRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.JSONResponse(200, contract.StringJSON[string]()))

	return []anvilhttp.RouteRegistration{
		bundles.Mount("portals.admin_bundles", "/admin/assets").Register(),
		session.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (string, error) {
			return "admin", nil
		}),
	}, nil
}

// PublicFallback keeps root files outside native API method matching.
func PublicFallback(services application.Services) ([]anvilhttp.Fallback, error) {
	public, err := application.Resolve(services, PublicKey)
	if err != nil {
		return nil, err
	}
	api, err := anvilhttp.ParsePathPrefix("/api")
	if err != nil {
		return nil, err
	}
	config := anvilhttp.DefaultFallbackConfig()
	config.Exclude = []anvilhttp.PathPrefix{api}
	return []anvilhttp.Fallback{public.Mount("portals.public_files", "/").Fallback(config)}, nil
}
