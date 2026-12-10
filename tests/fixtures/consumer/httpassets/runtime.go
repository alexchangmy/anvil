package httpassets

import (
	"context"
	stdhttp "net/http"
	"net/http/httputil"

	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// doc-example:begin portal-runtime-dto

//anvil:dto
type PortalRuntime struct {
	SiteName string `json:"site_name"`
}

// doc-example:end portal-runtime-dto

// doc-example:begin portal-runtime
func Runtime(siteName string) anvilhttp.SPARuntime {
	config := anvilhttp.DefaultSPARuntimeConfig()
	return anvilhttp.DefineSPARuntime(PortalRuntimeJSON(),
		func(ctx context.Context, request *stdhttp.Request) (PortalRuntime, error) {
			if err := ctx.Err(); err != nil {
				return PortalRuntime{}, err
			}
			return PortalRuntime{SiteName: siteName}, nil
		}, config)
}

// doc-example:end portal-runtime

// doc-example:begin configured-spa
func DeclareSPA(builder *application.Builder, source anvilhttp.AssetSource, runtimeData anvilhttp.SPARuntime) *application.Builder {
	spa := anvilhttp.DefaultSPAConfig()
	spa.Prefix, spa.Exclude = "/admin", []string{"/admin/api"}
	spa.Runtime = runtimeData
	return builder.Register(anvilhttp.AssetsModule("web.admin", AssetsKey, anvilhttp.DefaultAssetsConfig(source))).
		SPA("portal.admin", AssetsKey, spa)
}

// doc-example:end configured-spa

// doc-example:begin runtime-proxy
func DevelopmentProxy(proxy *httputil.ReverseProxy, runtimeData anvilhttp.SPARuntime, navigation func(*stdhttp.Request) bool) (stdhttp.Handler, error) {
	return runtimeData.WrapProxy(proxy, navigation)
}

// doc-example:end runtime-proxy
