package httpsecurity

import (
	"html/template"
	"net/http"

	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

func noncePolicy() anvilhttp.Middleware {
	// doc-example:begin http-content-security-policy-1
	policy := anvilhttp.CSPPolicy{
		DefaultSrc:     []anvilhttp.CSPSource{anvilhttp.CSPNone()},
		ScriptSrc:      []anvilhttp.CSPSource{anvilhttp.CSPNonceSource(), anvilhttp.CSPStrictDynamic()},
		ImgSrc:         []anvilhttp.CSPSource{anvilhttp.CSPSelf(), anvilhttp.CSPSchemeSource("data")},
		ConnectSrc:     []anvilhttp.CSPSource{anvilhttp.CSPHostSource("wss://events.example.test")},
		BaseURI:        []anvilhttp.CSPSource{anvilhttp.CSPNone()},
		FrameAncestors: []anvilhttp.CSPSource{anvilhttp.CSPNone()},
	}
	middleware := anvilhttp.ContentSecurityPolicy(anvilhttp.CSPConfig{
		Enforce: value.Set(policy),
	})
	// doc-example:end http-content-security-policy-1
	return middleware
}

func wasmPolicy() anvilhttp.CSPPolicy {
	// doc-example:begin http-content-security-policy-2
	policy := anvilhttp.CSPPolicy{
		DefaultSrc: []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		ScriptSrc:  []anvilhttp.CSPSource{anvilhttp.CSPSelf(), anvilhttp.CSPWasmUnsafeEval()},
		ConnectSrc: []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
	}
	// doc-example:end http-content-security-policy-2
	return policy
}

func analyticsSettings(settings application.Settings) application.Settings {
	// doc-example:begin http-content-security-policy-3
	settings.HTTP.CSPAllowlist.Presets = []anvilhttp.CSPPreset{
		anvilhttp.CSPPresetCloudflareWebAnalytics,
	}
	// doc-example:end http-content-security-policy-3
	return settings
}

func allowlistedHandler(settings application.Settings, router http.Handler) (http.Handler, error) {
	// doc-example:begin http-content-security-policy-4
	policy, err := anvilhttp.ApplyCSPAllowlist(anvilhttp.CSPPolicy{
		DefaultSrc: []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		ScriptSrc:  []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		ConnectSrc: []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		ImgSrc:     []anvilhttp.CSPSource{anvilhttp.CSPSelf()},
		FrameSrc:   []anvilhttp.CSPSource{anvilhttp.CSPNone()},
	}, settings.HTTP.CSPAllowlist)
	if err != nil {
		return nil, err
	}
	middleware := anvilhttp.ContentSecurityPolicy(anvilhttp.CSPConfig{
		Enforce: value.Set(policy),
	})
	return anvilhttp.ApplyMiddleware(router, middleware)
	// doc-example:end http-content-security-policy-4
}

func renderPage(writer http.ResponseWriter, request *http.Request, page *template.Template) {
	// doc-example:begin http-content-security-policy-5
	nonce, ok := anvilhttp.CSPNonceFromContext(request.Context())
	if !ok {
		// This handler requires a configured nonce policy.
		return
	}
	data := struct{ Nonce string }{Nonce: nonce.String()}
	if err := page.Execute(writer, data); err != nil {
		return
	}
	// doc-example:end http-content-security-policy-5
}
