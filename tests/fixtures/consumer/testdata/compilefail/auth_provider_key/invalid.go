package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

func bad() {
	_ = auth.DefineProvider("profiles", profiles.ProfileIdentity.Reference(model.ID[profiles.Profile]{}), func(context.Context, model.ID[articles.Author]) (value.Optional[profiles.Profile], error) {
		return value.Optional[profiles.Profile]{}, nil
	}, func(context.Context, profiles.Profile) (bool, error) { return true, nil })
}
