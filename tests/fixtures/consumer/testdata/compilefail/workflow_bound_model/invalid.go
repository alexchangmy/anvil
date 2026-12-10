package invalid

import (
	fixture "anvil.test/consumer/teamworkflow"
	"context"
	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

func bad(service *fixture.Service, ctx context.Context) {
	service.Patch(ctx, fixture.Actor{}, modelbinding.Input[fixture.ProjectPath, http.NoQuery, fixture.Patch, fixture.Project]{})
}
