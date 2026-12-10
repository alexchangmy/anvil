// Package httpcompression composes framework compression around an existing
// typed endpoint; domain services do not implement encoding or writer plumbing.
package httpcompression

import (
	"net/http"

	"anvil.test/consumer/httpendpoints"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func Handler(service httpendpoints.Service) (http.Handler, error) {
	router, err := httpendpoints.Router(service)
	if err != nil {
		return nil, err
	}
	config := anvilhttp.DefaultCompressionConfig()
	return anvilhttp.ApplyMiddleware(router, anvilhttp.Compression(config))
}

// EncodingNames lets inspection retain typed coding identifiers.
func EncodingNames() []anvilhttp.ContentEncoding {
	config := anvilhttp.DefaultCompressionConfig()
	names := make([]anvilhttp.ContentEncoding, len(config.Encoders))
	for i, encoder := range config.Encoders {
		names[i] = encoder.Encoding()
	}
	return names
}
