package invalid

import (
	"anvil.test/consumer/mutatorqueries"
)

var wrong string = mutatorqueries.MemberIdentity.ReferenceOf(mutatorqueries.Member{}).Key()
