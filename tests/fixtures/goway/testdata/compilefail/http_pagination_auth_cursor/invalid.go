package invalid

import (
	"anvil.test/goway/integrations"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var other anvilhttp.GuardBinding[OtherActor]

var _ = pagination.HandleAuthenticated(pagination.Authenticated(integrations.Cursor, other, other.AnyActor()), func(context.Context, integrations.Actor, integrations.CursorRequest) (integrations.CursorResult, error) {
	return integrations.CursorResult{}, nil
})
