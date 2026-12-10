package limiting_test

import (
	"anvil.test/consumer/limiting"
	"anvil.test/consumer/mutatorqueries"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/ratelimit"
	"github.com/alexchangmy/anvil/ratelimit/memory"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type frozen struct{}

func (frozen) Now() time.Time { return time.Unix(1, 0) }
func TestModelOwnedQuotaAcrossDomainAndHTTP(t *testing.T) {
	b, err := memory.New(20, frozen{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close() })
	store, err := ratelimit.NewStore(b, ratelimit.DefaultConfig(keyspace.Namespace{Application: "consumer", Environment: "test"}))
	if err != nil {
		t.Fatal(err)
	}
	limiter, err := limiting.Bind(store)
	if err != nil {
		t.Fatal(err)
	}
	id, err := model.NewIDAt[mutatorqueries.Member](time.Now())
	if err != nil {
		t.Fatal(err)
	}
	decision, err := limiting.AdmitExport(t.Context(), limiter, id, 59)
	if err != nil || !decision.Allowed || decision.Remaining != 1 {
		t.Fatal(decision, err)
	}
	handler, err := anvilhttp.ApplyMiddleware(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) { w.WriteHeader(204) }), limiting.MemberMiddleware(limiter, func(*stdhttp.Request) (model.ID[mutatorqueries.Member], error) { return id, nil }))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{204, 429} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if _, err := limiting.LoginMiddleware(store); err != nil {
		t.Fatal(err)
	}
}
