package httpsecurity

import (
	"net/http"
	"time"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

func secureHandler(router http.Handler) (http.Handler, error) {
	// doc-example:begin http-security-headers-1
	config := anvilhttp.DefaultSecurityHeadersConfig()
	config.Frame = anvilhttp.FrameSameOrigin
	config.Referrer = anvilhttp.ReferrerNoReferrer
	config.HSTS = value.Set(anvilhttp.HSTSPolicy{
		MaxAge: 24 * time.Hour,
	})
	return anvilhttp.ApplyMiddleware(router, anvilhttp.SecurityHeaders(config))
	// doc-example:end http-security-headers-1
}

func isolationPolicy(config anvilhttp.SecurityHeadersConfig) anvilhttp.SecurityHeadersConfig {
	// doc-example:begin http-security-headers-2
	config.CrossOriginOpener = anvilhttp.OpenerSameOrigin      // Cross-Origin-Opener-Policy
	config.CrossOriginEmbedder = anvilhttp.EmbedderRequireCORP // Cross-Origin-Embedder-Policy
	config.CrossOriginResource = anvilhttp.ResourceSameSite    // Cross-Origin-Resource-Policy
	config.Permissions = []anvilhttp.PermissionDirective{
		{Feature: anvilhttp.PermissionCamera}, // camera=()
		{Feature: anvilhttp.PermissionGeolocation, Self: true,
			Origins: []anvilhttp.Origin{"https://maps.example"}},
		{Feature: anvilhttp.PermissionFullscreen, Any: true}, // fullscreen=*
	}
	// doc-example:end http-security-headers-2
	return config
}

func buildHeader(config anvilhttp.SecurityHeadersConfig) anvilhttp.SecurityHeadersConfig {
	// doc-example:begin http-security-headers-3
	config.Extra = []anvilhttp.ResponseHeader{
		{Name: "X-Build", Value: "release-1"},
	}
	// doc-example:end http-security-headers-3
	return config
}
