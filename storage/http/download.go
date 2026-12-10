package http

import (
	"context"

	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/internal/callback"
	"github.com/alexchangmy/anvil/storage"
	"github.com/alexchangmy/anvil/value"
)

// Download defers opening until the typed HTTP handler and authorization succeed.
// It reuses Anvil's download response, including HEAD, conditional requests,
// byte ranges, presentation validation and automatic reader cleanup. Seeking
// streams provider ranges; no complete-object buffer or temporary download file
// is needed. Signed HTTP endpoints can protect local downloads with the existing
// URL signer. Never serve a managed local store with a filesystem file server.
func Download(disk *storage.Disk, key storage.ObjectKey, options storage.ReadOptions) anvilhttp.Download {
	return anvilhttp.DownloadFrom(func(ctx context.Context) (anvilhttp.DownloadContent, error) {
		body, info, err := disk.OpenSeek(ctx, key, options)
		if err != nil {
			return anvilhttp.DownloadContent{}, ResponseError(err)
		}
		return anvilhttp.DownloadContent{Body: body, MediaType: anvilhttp.MediaType(info.ContentType), Modified: info.Modified.UTC(), EntityTag: anvilhttp.EntityTag(info.ETag)}, nil
	})
}

// Stream works with any storage backend and defers opening to the response phase.
// It describes a finite stream with a known length; HTTP byte-range and validator
// negotiation require Download. WithName controls presentation, not object keys.
func Stream(disk *storage.Disk, key storage.ObjectKey, options storage.ReadOptions) anvilhttp.Stream {
	return anvilhttp.StreamFrom(func(ctx context.Context) (anvilhttp.StreamContent, error) {
		body, info, err := disk.Open(ctx, key, options)
		if err != nil {
			return anvilhttp.StreamContent{}, ResponseError(err)
		}
		return anvilhttp.StreamContent{Body: body, MediaType: anvilhttp.MediaType(info.Object.ContentType), Length: value.Set(info.Length)}, nil
	})
}

// ResponseError maps storage failures to the shared HTTP envelope. Capacity
// exhaustion (fault.Overloaded, LimitExceeded), disk or attachment manager
// shutdown, and deadlines are retryable 503 responses. Unclassified adapter
// failures remain 500.
// Use it after an application-level storage or attachment read, inside a deferred
// http.StreamFrom or http.DownloadFrom source. Handle application/domain errors
// separately first. A nil error returns nil; unclassified errors map to
// InternalError. The original cause is retained.
func ResponseError(err error) error {
	if err == nil {
		return nil
	}
	var failure *storage.Error
	if callback.ErrorAs(err, &failure) {
		switch failure.Code() {
		case storage.NotFound:
			return anvilhttp.NotFound.WithCause(err)
		case storage.Forbidden:
			return anvilhttp.Forbidden.WithCause(err)
		case storage.PreconditionFailed:
			return anvilhttp.PreconditionFailed.WithCause(err)
		case storage.RangeNotSatisfiable:
			return anvilhttp.RangeNotSatisfiable.WithCause(err)
		case storage.LimitExceeded, storage.Closed:
			return anvilhttp.Unavailable.WithCause(err)
		}
	}
	if callback.ErrorIs(err, fault.Overloaded) || callback.ErrorIs(err, fault.Closed) || callback.ErrorIs(err, context.DeadlineExceeded) || callback.ErrorIs(err, context.Canceled) {
		return anvilhttp.Unavailable.WithCause(err)
	}
	return anvilhttp.InternalError.WithCause(err)
}
