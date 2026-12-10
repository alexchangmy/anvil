package invalid

import (
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	"anvil.test/consumer/httpsigned"
	"anvil.test/consumer/models"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"time"
)

var wrong model.ID[models.Order]
var links httpsigned.Links
var _, _ = links.Preview.URL(context.Background(), anvilhttp.Origin("https://example.test"), httpkernel.UserPath{User: wrong}, httpquery.SearchInput{}, time.Time{})
