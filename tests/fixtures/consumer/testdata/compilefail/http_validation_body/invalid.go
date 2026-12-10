package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	http "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

var wrong validation.Rule[string]
var _ = http.ValidateBody[httpkernel.UserPath, httpquery.NearbyInput, httpdto.UpdateUser, httpdto.UserResponse](httpendpoints.Update, wrong)
