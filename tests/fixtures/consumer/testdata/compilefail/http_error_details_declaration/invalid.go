package invalid

import "anvil.test/consumer/clientcontracts"

var _ error = clientcontracts.MemberExists
