package invalid

import a "anvil.test/goway/models/identity"

var wrong string = a.MemberIdentity.ReferenceOf(a.Member{}).Key()
