package httpcompression

import (
	"net/http"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func compressedHandler(router http.Handler) (http.Handler, error) {
	// doc-example:begin http-compression-1
	return anvilhttp.ApplyMiddleware(
		router,
		anvilhttp.Compression(anvilhttp.DefaultCompressionConfig()),
	)
	// doc-example:end http-compression-1
}

func compressionConfig() anvilhttp.CompressionConfig {
	// doc-example:begin http-compression-2
	config := anvilhttp.DefaultCompressionConfig()
	config.Encoders = []anvilhttp.CompressionEncoder{
		anvilhttp.GzipCompression(anvilhttp.GzipFastest),
		anvilhttp.BrotliCompression(anvilhttp.BrotliQuality(4), anvilhttp.BrotliWindow(20)),
	}
	// doc-example:end http-compression-2
	return config
}

func compressedETags(router http.Handler) (http.Handler, error) {
	// doc-example:begin http-compression-3
	return anvilhttp.ApplyMiddleware(
		router,
		anvilhttp.ETags(anvilhttp.DefaultETagConfig()),
		anvilhttp.Compression(anvilhttp.DefaultCompressionConfig()),
	)
	// doc-example:end http-compression-3
}
