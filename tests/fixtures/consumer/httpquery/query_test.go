package httpquery_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"anvil.test/consumer/httpquery"
	"anvil.test/consumer/models"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

func TestConsumerQueryContracts(t *testing.T) {
	ctx := context.Background()
	limits := anvilhttp.QueryLimits{Bytes: 2048, Pairs: 32, Issues: 8}
	parameters := httpquery.SearchInputDescriptor()
	input, err := anvilhttp.DecodeQuery(parameters, ctx, "q=Jane+Doe&status=active&status=disabled&user=0192f915-3cf3-7000-8000-000000000001", limits)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(input.Statuses, []models.Status{models.StatusActive, models.StatusDisabled}) {
		t.Fatal("generated enum codec was not reused")
	}
	input.Search = value.Set("李 + Smith")
	encoded, err := anvilhttp.EncodeQuery(parameters, ctx, input, limits)
	if err != nil {
		t.Fatal(err)
	}
	again, err := anvilhttp.DecodeQuery(parameters, ctx, encoded, limits)
	if err != nil || !reflect.DeepEqual(input, again) {
		t.Fatalf("round trip: %v", err)
	}
	_, err = anvilhttp.DecodeQuery(parameters, ctx, "status=active&status=unknown&user="+input.User.String(), limits)
	var failure *anvilhttp.QueryError
	if !errors.As(err, &failure) || failure.Issues()[0].Path != "/status/1" {
		t.Fatalf("enum membership failure: %v", err)
	}
	input.Statuses = []models.Status{"unknown"}
	if output, err := anvilhttp.EncodeQuery(parameters, ctx, input, limits); output != "" || err == nil {
		t.Fatal("invalid enum output accepted")
	}
}
