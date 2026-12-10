package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func bad(user profiles.Profile, scopes auth.AccessScopes[articles.Author]) {
	_, _ = auth.NewScopedProof[profiles.Profile, model.ID[profiles.Profile]](profiles.ProfileIdentity.ReferenceOf(user), auth.Authenticated, scopes)
}
