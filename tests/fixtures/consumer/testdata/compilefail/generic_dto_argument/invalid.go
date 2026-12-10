package invalid

import "anvil.test/consumer/genericdto"

var _ = genericdto.EnvelopeJSON[genericdto.ProjectDTO](genericdto.UserDTOJSON())
