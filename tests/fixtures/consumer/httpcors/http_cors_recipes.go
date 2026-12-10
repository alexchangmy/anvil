package httpcors

import (
	"net/http"
	"time"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func browserHandler(router http.Handler) (http.Handler, error) {
	// doc-example:begin http-cors-1
	return anvilhttp.ApplyMiddleware(router, anvilhttp.CORS(anvilhttp.CORSConfig{
		Origins:       []anvilhttp.Origin{"https://console.example.test"},
		Methods:       []anvilhttp.Method{anvilhttp.PATCH},
		Headers:       []anvilhttp.HeaderName{"Content-Type", "Authorization"},
		ExposeHeaders: []anvilhttp.HeaderName{"X-Request-Id"},
		Credentials:   true,
		MaxAge:        10 * time.Minute,
	}))
	// doc-example:end http-cors-1
}

func browserOrigins() anvilhttp.CORSConfig {
	// doc-example:begin http-cors-2
	config := anvilhttp.CORSConfig{
		Origins:        []anvilhttp.Origin{"https://console.example.com"},
		OriginPatterns: []anvilhttp.OriginPattern{"capacitor://localhost", "https://*.tenants.example.com"},
		Methods:        []anvilhttp.Method{anvilhttp.PATCH},
	}
	// doc-example:end http-cors-2
	return config
}

func publicPathPolicy() anvilhttp.CORSConfig {
	// doc-example:begin http-cors-3
	config := anvilhttp.CORSConfig{
		Origins: []anvilhttp.Origin{"https://console.example.com"},
		Paths: []anvilhttp.CORSPath{
			{Prefix: "/public", Policy: anvilhttp.CORSConfig{AnyOrigin: true, AnyMethod: true}},
		},
	}
	// doc-example:end http-cors-3
	return config
}
