package http_test

import (
	"encoding/json"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestErrorContractMatchesActualEnvelopeAndOwnsMetadata(t *testing.T) {
	dto := anvilhttp.ErrorResponseJSON()
	info, err := dto.Description()
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []anvilhttp.ErrorResponse{
		{Status: 404, Code: anvilhttp.NotFound, Message: "Resource not found"},
		{Status: 422, Code: anvilhttp.ValidationFailed, Message: "Validation failed", RequestID: "request-1", IssuesTruncated: true, Issues: []contract.Issue{{Path: "/body/name", Code: "anvil.non_blank", LabelKey: "profile.name"}}},
	} {
		wire, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := dto.Decode(t.Context(), wire, anvilhttp.DefaultEndpointLimits().Response)
		if err != nil || decoded.Status != input.Status || decoded.Code != input.Code {
			t.Fatal("error contract differs from runtime wire", err)
		}
	}
	for _, wire := range []string{`{"status":"404","error_code":"not_found","message":"Missing"}`, `{"status":404,"message":"Missing"}`, `{"status":404,"error_code":"not_found","message":"Missing","private":"secret"}`} {
		if _, err := dto.Decode(t.Context(), []byte(wire), anvilhttp.DefaultEndpointLimits().Response); err == nil {
			t.Fatal("invalid error shape accepted")
		}
	}
	info.Types[0].ID = "changed"
	again, err := dto.Description()
	if err != nil || again.Types[0].ID == "changed" {
		t.Fatal("metadata aliases caller")
	}
}
