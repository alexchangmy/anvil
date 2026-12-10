package invalid

import (
	"anvil.test/consumer/profiles"
	"github.com/alexchangmy/anvil/auth"
)

func bad() {
	_, _ = auth.NewProof(profiles.ProfileIdentity.ReferenceOf(profiles.Profile{}), "authenticated")
}
