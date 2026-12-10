package model_accessor_nullable

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models/mutators"
)

func invalid(v m.Member) c.DisplayLabel { result, _ := v.AccessNote(); return result }
