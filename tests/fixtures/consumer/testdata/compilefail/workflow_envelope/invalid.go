package invalid

import (
	"anvil.test/consumer/genericdto"
	fixture "anvil.test/consumer/teamworkflow"
)

var _ fixture.ActionEnvelope = genericdto.Envelope[fixture.ProjectView]{}
