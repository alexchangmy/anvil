package httpsecurity

import (
	"net/http"

	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

// AllowlistedPageHandler keeps the application policy explicit and takes the
// framework-owned allowlist from the loaded HTTP settings.
func AllowlistedPageHandler(settings application.HTTPSettings) (http.Handler, error) {
	policy, err := anvilhttp.ApplyCSPAllowlist(anvilhttp.CSPPolicy{
		DefaultSrc: []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		ScriptSrc:  []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		ConnectSrc: []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		ImgSrc:     []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		FrameSrc:   []anvilhttp.CSPSource{anvilhttp.CSPNone()},
		ObjectSrc:  []anvilhttp.CSPSource{anvilhttp.CSPNone()},
	}, settings.CSPAllowlist)
	if err != nil {
		return nil, err
	}
	return anvilhttp.ApplyMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><title>Allowlisted page</title>"))
	}), anvilhttp.ContentSecurityPolicy(anvilhttp.CSPConfig{Enforce: value.Set(policy)}))
}
