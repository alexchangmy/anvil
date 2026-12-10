package httpassets

import (
	stdhttp "net/http"

	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// DeclareFallbacks demonstrates root public assets beside a scoped development
// proxy. The caller supplies its proxy and application-rendered navigation page.
// doc-example:begin configured-fallbacks
func DeclareFallbacks(builder *application.Builder, source anvilhttp.AssetSource, proxy, lost stdhttp.Handler) (*application.Builder, error) {
	api, err := anvilhttp.ParsePathPrefix("/api")
	if err != nil {
		return nil, err
	}
	account, err := anvilhttp.ParsePathPrefix("/account")
	if err != nil {
		return nil, err
	}
	bundles, err := anvilhttp.ParsePathPrefix("/account/_assets")
	if err != nil {
		return nil, err
	}
	return builder.Register(anvilhttp.AssetsModule("web.public", AssetsKey, anvilhttp.DefaultAssetsConfig(source))).
		Fallback(func(services application.Services) ([]anvilhttp.Fallback, error) {
			assets, err := application.Resolve(services, AssetsKey)
			if err != nil {
				return nil, err
			}
			publicConfig := anvilhttp.DefaultFallbackConfig()
			publicConfig.Exclude = []anvilhttp.PathPrefix{api, account}
			proxyConfig := anvilhttp.DefaultFallbackConfig()
			proxyConfig.Exclude = []anvilhttp.PathPrefix{bundles}
			return []anvilhttp.Fallback{
				assets.Mount("web.public", "/").WithNavigationFallback(lost).Fallback(publicConfig),
				anvilhttp.DefineFallback("web.account.dev", account, proxy, proxyConfig),
			}, nil
		}), nil
}

// doc-example:end configured-fallbacks

// doc-example:begin router-fallback
func RouterFallback(router *anvilhttp.Router, handler stdhttp.Handler) (*anvilhttp.Router, error) {
	root, err := anvilhttp.ParsePathPrefix("/")
	if err != nil {
		return nil, err
	}
	api, err := anvilhttp.ParsePathPrefix("/api")
	if err != nil {
		return nil, err
	}
	config := anvilhttp.DefaultFallbackConfig()
	config.Exclude = []anvilhttp.PathPrefix{api}
	return router.WithFallbacks(anvilhttp.DefineFallback("pages.missing", root, handler, config))
}

// doc-example:end router-fallback
