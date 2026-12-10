// Package limiting proves typed domain and HTTP rate-limit usage from a consumer.
package limiting

import (
	"context"
	stdhttp "net/http"
	"net/netip"

	"anvil.test/consumer/mutatorqueries"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/ratelimit"
)

// Member identifies the application model used by these quotas.
type Member = mutatorqueries.Member

// MemberRequests is shared across explicitly selected member routes and kernels.
// doc-example:begin member-limit-declaration
var MemberRequests = ratelimit.Define("member-requests", keyspace.TextKeys[model.ID[Member]](), ratelimit.PerMinute(60))

// doc-example:end member-limit-declaration
var LoginIPs = ratelimit.Define("login-ip", keyspace.TextKeys[netip.Addr](), ratelimit.PerMinute(10))

type MemberLimiter = ratelimit.Limiter[model.ID[mutatorqueries.Member]]

func Bind(store *ratelimit.Store) (MemberLimiter, error) { return MemberRequests.Bind(store) }

// AdmitExport consumes an explicit cost using the same model-owned quota.
func AdmitExport(ctx context.Context, limiter MemberLimiter, id model.ID[mutatorqueries.Member], cost uint32) (ratelimit.Decision, error) {
	return limiter.Take(ctx, id, cost)
}

// MemberMiddleware accepts the application's concrete model-key resolver. Use
// ActorMiddleware when the resolver reads the authenticated model.
func MemberMiddleware(limiter MemberLimiter, resolve func(*stdhttp.Request) (model.ID[mutatorqueries.Member], error)) anvilhttp.Middleware {
	return anvilhttp.RateLimit(limiter, resolve)
}
func LoginMiddleware(store *ratelimit.Store) (anvilhttp.Middleware, error) {
	limiter, err := LoginIPs.Bind(store)
	if err != nil {
		return anvilhttp.Middleware{}, err
	}
	return anvilhttp.RateLimitByIP(limiter), nil
}
