package invalid

import (
	"anvil.test/consumer/linkqueries"
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/model"
)

var wrong model.Reference[linkqueries.Member, model.ID[mutatorqueries.Member]] = mutatorqueries.MemberIdentity.ReferenceOf(mutatorqueries.Member{})
