package httpsecurity

import (
	"html/template"
	"net/http"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

// PageHandler demonstrates native HTML rendering with a typed request nonce.
// Domain templates stay in the consumer; Anvil owns policy and nonce handling.
func PageHandler() (http.Handler, error) {
	page, err := template.New("page").Parse(`<!doctype html><title>Anvil</title><script nonce="{{.Nonce}}">document.title = "Anvil";</script>`)
	if err != nil {
		return nil, err
	}
	policy := anvilhttp.CSPPolicy{
		DefaultSrc:     []anvilhttp.CSPSource{anvilhttp.CSPNone()},
		ScriptSrc:      []anvilhttp.CSPSource{anvilhttp.CSPNonceSource(), anvilhttp.CSPStrictDynamic()},
		BaseURI:        []anvilhttp.CSPSource{anvilhttp.CSPNone()},
		FrameAncestors: []anvilhttp.CSPSource{anvilhttp.CSPNone()},
	}
	policy.ReportTo = anvilhttp.CSPReportGroup("csp")
	config := anvilhttp.CSPConfig{
		Enforce: value.Set(policy),
		ReportOnly: value.Set(anvilhttp.CSPPolicy{
			ScriptSrc: []anvilhttp.CSPSource{anvilhttp.CSPNonceSource()},
			ReportURI: []anvilhttp.CSPReportURI{"/reports/csp"},
		}),
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, ok := anvilhttp.CSPNonceFromContext(r.Context())
		if !ok {
			http.Error(w, "Missing content policy", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// Reporting routes are separate application registrations; this fixture
		// only demonstrates the policy and corresponding trusted script tag.
		_ = page.Execute(w, struct{ Nonce string }{Nonce: nonce.String()})
	})
	return anvilhttp.ApplyMiddleware(handler,
		anvilhttp.SecurityHeaders(anvilhttp.DefaultSecurityHeadersConfig()),
		anvilhttp.ContentSecurityPolicy(config),
	)
}
