package httpassets

import (
	stdhttp "net/http"
	"path"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

// doc-example:begin dev-proxy-fallback
// AdminDevelopment proxies the admin portal to its Vite server. The portal owns
// its prefix, its API exclusion and which requests are documents.
func AdminDevelopment(port uint16, runtimeData anvilhttp.SPARuntime) (anvilhttp.Fallback, error) {
	admin, err := anvilhttp.ParsePathPrefix("/admin")
	if err != nil {
		return anvilhttp.Fallback{}, err
	}
	api, err := anvilhttp.ParsePathPrefix("/admin/api")
	if err != nil {
		return anvilhttp.Fallback{}, err
	}
	config := anvilhttp.DefaultFallbackConfig()
	config.Exclude = []anvilhttp.PathPrefix{api}
	navigation := func(r *stdhttp.Request) bool {
		extension := path.Ext(r.URL.Path)
		return extension == "" || extension == ".html"
	}
	return anvilhttp.DevProxyFallback("web.admin.dev", admin, port, runtimeData, navigation, config)
}

// doc-example:end dev-proxy-fallback
