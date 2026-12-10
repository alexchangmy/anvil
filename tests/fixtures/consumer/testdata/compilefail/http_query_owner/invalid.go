package invalid

import (
	"context"

	"anvil.test/consumer/httpquery"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func Encode() {
	_, _ = anvilhttp.EncodeQuery[httpquery.SearchInput](httpquery.SearchParameters, context.Background(), httpquery.OtherInput{}, anvilhttp.QueryLimits{})
}
