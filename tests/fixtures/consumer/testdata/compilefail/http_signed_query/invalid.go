package invalid

import (
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	"anvil.test/consumer/httpsigned"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"time"
)

var links httpsigned.Links
var _, _ = links.Preview.URL(context.Background(), anvilhttp.Origin("https://example.test"), httpkernel.UserPath{}, httpquery.OtherInput{}, time.Time{})
