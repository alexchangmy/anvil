package httpkernel

import (
	"encoding/json"
	"io"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type routeMember struct{}
type memberPath struct{ Member model.ID[routeMember] }

var memberShow = func() anvilhttp.Route[memberPath] {
	membersShowRoute := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{ID: "members.show", Method: anvilhttp.GET, Access: anvilhttp.Public},
		anvilhttp.DefinePath("/members/{member}",
			anvilhttp.Param("member", anvilhttp.ModelIDPath[routeMember](), func(path *memberPath) *model.ID[routeMember] { return &path.Member }),
		),
	)
	return anvilhttp.ConfigureRoute(membersShowRoute, anvilhttp.Within(anvilhttp.DefineScope("/api", "api")))
}()

// This fixture explicitly uses the raw payload adapter. Typed request/response
// DTO discovery is the next HTTP slice; path identity is already compiler checked.
func TestTypedNamedRoutesFromIndependentConsumer(t *testing.T) {
	id, err := model.NewIDAt[routeMember](time.Now())
	if err != nil {
		t.Fatal(err)
	}
	router, err := anvilhttp.NewRouter(anvilhttp.HandleRaw(memberShow, func(w stdhttp.ResponseWriter, r *stdhttp.Request, path memberPath) {
		info, ok := anvilhttp.MatchedRoute(r.Context())
		if !ok || info.ID != anvilhttp.RouteIDOf(memberShow) || !info.Raw {
			t.Error("route metadata did not match its declaration")
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(struct {
			ID model.ID[routeMember] `json:"id"`
		}{ID: path.Member}); err != nil {
			t.Error(err)
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(router)
	defer server.Close()
	location, err := anvilhttp.RouteURL(memberShow, memberPath{Member: id})
	if err != nil || location != "/api/members/"+id.String() {
		t.Fatalf("typed URL: %q %v", location, err)
	}
	client := server.Client()
	client.Timeout = 2 * time.Second
	response, err := client.Get(server.URL + location)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var body struct {
		ID model.ID[routeMember] `json:"id"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 || body.ID != id {
		t.Fatal("typed path did not reach raw consumer handler")
	}
	request, err := stdhttp.NewRequestWithContext(t.Context(), "DELETE", server.URL+location, nil)
	if err != nil {
		t.Fatal(err)
	}
	denied, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer denied.Body.Close()
	var failure anvilhttp.ErrorResponse
	if err := json.NewDecoder(denied.Body).Decode(&failure); err != nil {
		t.Fatal(err)
	}
	if denied.StatusCode != 405 || failure.Code != anvilhttp.MethodNotAllowed || denied.Header.Get("Allow") != "GET, HEAD" {
		t.Fatalf("typed failure: %+v", failure)
	}
	head, err := client.Head(server.URL + location)
	if err != nil {
		t.Fatal(err)
	}
	defer head.Body.Close()
	data, err := io.ReadAll(head.Body)
	if err != nil || len(data) != 0 || head.StatusCode != 200 {
		t.Fatalf("HEAD wire response: status %d bytes %d err %v", head.StatusCode, len(data), err)
	}
}
