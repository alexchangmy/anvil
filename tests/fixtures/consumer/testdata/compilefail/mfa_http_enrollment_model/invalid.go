package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/clock"
	h "github.com/alexchangmy/anvil/http"
)

func wrong() {
	r := h.DefineRoute(h.RouteSpec{ID: "mfa", Method: h.POST, Access: h.Public}, h.StaticPath("/mfa"))
	e := h.DefineEndpoint(r, h.EmptyQuery(), h.EmptyBody(), h.MFAEnrollmentResponse[multifactor.Account](200, clock.System{}))
	e.Handle(func(context.Context, h.Input[h.NoPath, h.NoQuery, h.NoBody]) (mfa.Enrollment[recovering.Member], error) {
		return mfa.Enrollment[recovering.Member]{}, nil
	})
}
