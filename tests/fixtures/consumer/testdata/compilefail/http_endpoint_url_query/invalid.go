package invalid

import (
	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	"context"
)

var _, _ = httpendpoints.Update.URL(context.Background(), httpkernel.UserPath{}, httpquery.OtherInput{})
