package invalid

import (
	fixture "anvil.test/consumer/teamworkflow"
)

func bad() { fixture.ActionFromQueued(fixture.ProjectView{}) }
