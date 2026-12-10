package invalid

import "anvil.test/consumer/httpkernel"

var state string
var _ = httpkernel.UserFeedPath{Status: state}
