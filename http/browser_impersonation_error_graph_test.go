package http_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexchangmy/anvil/auth/session"
	sessionpg "github.com/alexchangmy/anvil/auth/session/postgres"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/internal/errorgraphtest"
	"github.com/alexchangmy/anvil/model"
)

type failingResumeBackend struct {
	*sessionpg.Backend
	failure atomic.Pointer[errorgraphtest.Error]
	calls   atomic.Int32
}

func (b *failingResumeBackend) List(ctx context.Context, address session.Address, subject model.Identity, limit int) ([]session.Record, error) {
	if cause := b.failure.Load(); cause != nil {
		b.calls.Add(1)
		return nil, cause
	}
	return b.Backend.List(ctx, address, subject, limit)
}
func TestStopImpersonatingContainsBackendErrorMatching(t *testing.T) {
	for _, mode := range []string{"cycle", "panic", "goexit"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			var backend *failingResumeBackend
			s := browserPrepareWithBackend(t, func(raw *sessionpg.Backend) session.Backend {
				backend = &failingResumeBackend{Backend: raw}
				return backend
			})
			impersonation, err := session.NewImpersonation(s.sessions, s.sessions, time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			login := anvilhttp.ConfigureEndpoint(browserEndpoint("/login", anvilhttp.POST, anvilhttp.Public), anvilhttp.Use(s.web.Middleware())).Handle(func(ctx context.Context, _ authInput) (anvilhttp.NoContent, error) {
				_, err := s.web.Login(ctx, browserProof(t), session.IssueOptions{})
				return anvilhttp.NoContent{}, err
			})
			guarded := func(path string) anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, authAccount, anvilhttp.NoContent] {
				binding := authBinding(t, s.web.Authentication(), s.web.Guard())
				return anvilhttp.Authenticated(browserEndpoint(path, anvilhttp.POST, anvilhttp.Guarded), binding, binding.AnyActor())
			}
			start := guarded("/start").Handle(func(ctx context.Context, _ authAccount, _ authInput) (anvilhttp.NoContent, error) {
				_, err := s.web.Impersonate(ctx, impersonation, authAccount{ID: 9}.reference(), time.Minute)
				return anvilhttp.NoContent{}, err
			})
			var retained error
			stop := guarded("/stop").Handle(func(ctx context.Context, _ authAccount, _ authInput) (anvilhttp.NoContent, error) {
				_, retained = s.web.StopImpersonating(ctx, impersonation)
				return anvilhttp.NoContent{}, retained
			})
			router, err := anvilhttp.NewRouter(login, start, stop)
			if err != nil {
				t.Fatal(err)
			}
			admin := issuedCookie(t, browserServe(router, "POST", "/login", nil))
			acting := issuedCookie(t, browserServe(router, "POST", "/start", admin))
			cause := &errorgraphtest.Error{Mode: mode}
			backend.failure.Store(cause)
			response := browserServe(router, "POST", "/stop", acting)
			if response.Code != 500 || !errors.Is(retained, cause) || response.Header().Get("Set-Cookie") != "" || backend.calls.Load() != 1 || cause.Formatted.Load() != 0 || cause.Visits.Load() > 2048 {
				t.Fatal("resume error changed cookie or escaped containment", response.Code, cause.Visits.Load())
			}
		})
	}
}
