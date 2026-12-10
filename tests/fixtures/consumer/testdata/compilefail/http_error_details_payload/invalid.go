package invalid

import "anvil.test/consumer/clientcontracts"

var _ = clientcontracts.MemberExists.New(clientcontracts.MemberCreated{})
