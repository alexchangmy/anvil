package invalid

import (
	uploads "anvil.test/consumer/httpuploads"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Rules(uploads.ProfileInputValidationFields().Attachment, validation.MaxLength[string](10))
