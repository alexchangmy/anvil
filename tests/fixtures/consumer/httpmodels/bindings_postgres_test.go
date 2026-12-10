package httpmodels_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"anvil.test/consumer/httpmodels"
	"anvil.test/consumer/internal/queryfixture"
	"anvil.test/consumer/models"
	"anvil.test/consumer/retrievalqueries"
	"anvil.test/consumer/softqueries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/model"
)

type countedExecutor struct {
	database.Executor
	queries int
}

func (e *countedExecutor) Query(ctx context.Context, statement string, args ...any) (*database.Rows, error) {
	e.queries++
	return e.Executor.Query(ctx, statement, args...)
}

func request(t *testing.T, ctx context.Context, handler http.Handler, url string, status int) {
	t.Helper()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", url, nil).WithContext(ctx))
	if w.Code != status {
		t.Errorf("%s: %d %s", url, w.Code, w.Body.String())
	}
}

func TestPostgresModelBindingHydratesUUIDOnceAndPreservesScope(t *testing.T) {
	queryfixture.RunJoins(t, func(tx *database.Tx, users []models.User) error {
		reader := &countedExecutor{Executor: tx}
		r, err := httpmodels.Router(reader, httpmodels.Show, httpmodels.Presenter{}.Show)
		if err != nil {
			return err
		}
		ctx := t.Context()
		for _, test := range []struct {
			key           string
			status, calls int
		}{
			{users[0].ID.String(), 200, 1}, {users[1].ID.String(), 404, 1},
			{"018f47aa-7c89-7f10-bf8f-9df04f572d86", 404, 1}, {"invalid", 400, 0},
		} {
			before := reader.queries
			request(t, ctx, r, "/api/users/"+test.key, test.status)
			if reader.queries-before != test.calls {
				t.Error("lookup repeated or malformed key reached database")
			}
		}
		// Refresh model state on the next request; no request-global model cache.
		if _, err := orm.Update(ctx, tx, models.Users.Table.Query(), models.Users.Table.Key(), users[0].ID, orm.Set(models.Users.Status, models.StatusDisabled)); err != nil {
			return err
		}
		request(t, ctx, r, "/api/users/"+users[0].ID.String(), 404)
		orders, err := orm.All(ctx, tx, models.Orders.Query().Where(orm.Eq(models.Orders.BuyerID, users[2].ID)))
		if err != nil {
			return err
		}
		if len(orders) != 0 {
			return errors.New("unexpected seeded child")
		}
		order, err := orm.Require(ctx, tx, models.Orders.Query().Where(orm.Eq(models.Orders.BuyerID, users[0].ID)))
		if err != nil {
			return err
		}
		resolver := httpmodels.OrderWithinUser(tx)
		if got, err := modelbinding.Resolve(resolver, ctx, httpmodels.OrderPath{User: users[0].ID, Order: order.ID}); err != nil || got.BuyerID != users[0].ID {
			return errors.New("parent-scoped child did not hydrate")
		}
		if _, err := modelbinding.Resolve(resolver, ctx, httpmodels.OrderPath{User: users[2].ID, Order: order.ID}); !errors.Is(err, anvilhttp.NotFound) {
			return errors.New("child escaped its declared parent")
		}
		return nil
	})
}

func TestPostgresModelBindingNaturalKeysAndSoftDeleteVisibility(t *testing.T) {
	queryfixture.Run(t, func(tx *database.Tx, _ []models.User) error {
		ctx := t.Context()
		for _, ddl := range []string{
			`CREATE TABLE countries(code text PRIMARY KEY,name text NOT NULL)`,
			`CREATE TABLE write_records(code bigint PRIMARY KEY,name text NOT NULL,enabled boolean NOT NULL DEFAULT true,note text,amount numeric NOT NULL DEFAULT 0)`,
			`CREATE TABLE soft_groups(code text PRIMARY KEY,name text NOT NULL,deleted_at timestamptz)`,
		} {
			if _, err := tx.Exec(ctx, ddl); err != nil {
				return err
			}
		}
		if _, err := orm.Insert(ctx, tx, models.Countries.Table, orm.Set(models.Countries.Key(), "a/b + %"), orm.Set(models.Countries.Name, "country")); err != nil {
			return err
		}
		if _, err := orm.Insert(ctx, tx, models.WriteRecords.Table, orm.Set(models.WriteRecords.Key(), 42), orm.Set(models.WriteRecords.Name, "record")); err != nil {
			return err
		}

		countriesShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "countries.show", Method: anvilhttp.GET, Access: anvilhttp.Public},
			anvilhttp.DefinePath("/countries/{country}", anvilhttp.Param("country", anvilhttp.StringPath[models.CountryCode](), func(p *httpmodels.CountryPath) *models.CountryCode { return &p.Country })))
		countries := anvilhttp.DefineEndpoint(
			countriesShowRoute,
			anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

		countriesShowBinding := anvilhttp.ForBinding(countries)

		countryResolver := httpmodels.CountryByCode(tx)
		countryRoute := modelbinding.Bind(countriesShowBinding, countryResolver).Handle(func(_ context.Context, in modelbinding.Input[httpmodels.CountryPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.Country]) (anvilhttp.NoContent, error) {
			if in.Model.Code != "a/b + %" || in.Model.Name != "country" {
				return anvilhttp.NoContent{}, errors.New("natural key hydration failed")
			}
			return anvilhttp.NoContent{}, nil
		})

		type numberPath struct{ Code models.RecordKey }

		recordsShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "records.show", Method: anvilhttp.GET, Access: anvilhttp.Public},
			anvilhttp.DefinePath("/records/{record}", anvilhttp.Param("record", anvilhttp.IntegerPath[models.RecordKey](), func(p *numberPath) *models.RecordKey { return &p.Code })))
		records := anvilhttp.DefineEndpoint(
			recordsShowRoute,
			anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

		recordsShowBinding := anvilhttp.ForBinding(records)
		txEndpoint := modelbinding.ByKey(tx, orm.Keyed(models.WriteRecords.Query(), models.WriteRecords.Key()), func(p numberPath) models.RecordKey { return p.Code })

		recordRoute := modelbinding.Bind(recordsShowBinding, txEndpoint).Handle(func(_ context.Context, in modelbinding.Input[numberPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.WriteRecord]) (anvilhttp.NoContent, error) {
			if in.Model.Code != 42 || in.Model.Name != "record" {
				return anvilhttp.NoContent{}, errors.New("numeric key hydration failed")
			}
			return anvilhttp.NoContent{}, nil
		})

		r, err := anvilhttp.NewRouter(countryRoute, recordRoute)
		if err != nil {
			return err
		}
		url, err := countries.URL(ctx, httpmodels.CountryPath{Country: "a/b + %"}, anvilhttp.NoQuery{})
		if err != nil {
			return err
		}
		request(t, ctx, r, url, 204)
		request(t, ctx, r, "/countries/missing", 404)
		request(t, ctx, r, "/records/42", 204)
		request(t, ctx, r, "/records/99", 404)
		request(t, ctx, r, "/records/no-number", 400)
		groups := softqueries.Groups.Query()
		group, err := orm.Insert(ctx, tx, softqueries.Groups.Table, orm.Set(softqueries.Groups.Key(), "hidden"), orm.Set(softqueries.Groups.Name, "group"))
		if err != nil {
			return err
		}
		if _, err := orm.Delete(ctx, tx, softqueries.Groups.Table.Query(), softqueries.Groups.Table.Key(), group.Code); err != nil {
			return err
		}
		type groupPath struct{ Code softqueries.GroupCode }
		selectKey := func(p groupPath) softqueries.GroupCode { return p.Code }
		visibleGroupResolver := modelbinding.ByKey(tx, orm.Keyed(groups, softqueries.Groups.Key()), selectKey)
		if _, err := modelbinding.Resolve(visibleGroupResolver, ctx, groupPath{group.Code}); !errors.Is(err, anvilhttp.NotFound) {
			return errors.New("default binding exposed deleted model")
		}
		allGroupResolver := modelbinding.ByKey(tx, orm.Keyed(groups.WithTrashed(), softqueries.Groups.Key()), selectKey)
		got, err := modelbinding.Resolve(allGroupResolver, ctx, groupPath{group.Code})
		if err != nil || got.DeletedAt.IsNull() {
			return errors.New("explicit deleted visibility lost")
		}
		return nil
	})
}

func TestPostgresModelBindingRetainsRetrievedHooksAndStoredFields(t *testing.T) {
	queryfixture.Run(t, func(tx *database.Tx, _ []models.User) error {
		ctx := t.Context()
		if _, err := tx.Exec(ctx, `CREATE TABLE retrieval_members(id uuid PRIMARY KEY,name text NOT NULL,nickname text,parent_id uuid)`); err != nil {
			return err
		}
		q := retrievalqueries.Members.Query()
		parent, err := orm.Insert(ctx, tx, retrievalqueries.Members.Table, orm.Set(retrievalqueries.Members.Name, " PARENT "))
		if err != nil {
			return err
		}
		child, err := orm.Insert(ctx, tx, retrievalqueries.Members.Table, orm.Set(retrievalqueries.Members.Name, " CHILD "), orm.Set(retrievalqueries.Members.ParentID, parent.ID))
		if err != nil {
			return err
		}
		type memberPath struct {
			ID model.ID[retrievalqueries.Member]
		}
		resolver := modelbinding.ByKey(tx, orm.Keyed(q.With(retrievalqueries.MemberLinks.Parent), retrievalqueries.Members.Key()), func(p memberPath) model.ID[retrievalqueries.Member] { return p.ID })

		retrievalShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "retrieval.show", Method: anvilhttp.GET, Access: anvilhttp.Public},
			anvilhttp.DefinePath("/retrieval/{member}", anvilhttp.Param("member", anvilhttp.ModelIDPath[retrievalqueries.Member](), func(p *memberPath) *model.ID[retrievalqueries.Member] { return &p.ID })))
		endpoint := anvilhttp.DefineEndpoint(
			retrievalShowRoute,
			anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

		handled := 0

		retrievalShowBinding := anvilhttp.ForBinding(endpoint)

		r, err := anvilhttp.NewRouter(modelbinding.Bind(retrievalShowBinding, resolver).Handle(func(_ context.Context, in modelbinding.Input[memberPath, anvilhttp.NoQuery, anvilhttp.NoBody, retrievalqueries.Member]) (anvilhttp.NoContent, error) {
			handled++
			name, err := in.Model.AccessName()
			if err != nil {
				return anvilhttp.NoContent{}, err
			}
			optional, set := in.Model.Parent.Get()
			loaded, present := optional.Get()
			if in.Model.Name != "child" || name != "CHILD" || !set || !present || loaded.ID != parent.ID {
				return anvilhttp.NoContent{}, errors.New("stored field, getter or eager relation lost")
			}
			return anvilhttp.NoContent{}, nil
		}))

		if err != nil {
			return err
		}
		url := "/retrieval/" + child.ID.String()
		trace := &retrievalqueries.Trace{}
		request(t, retrievalqueries.WithTrace(ctx, trace), r, url, 204)
		if handled != 1 || len(trace.Calls) != 2 || strings.Join(trace.Names, ",") != "child,parent" {
			return errors.New("retrieval hooks lost or duplicated")
		}
		veto := &retrievalqueries.Trace{FailAt: "local"}
		request(t, retrievalqueries.WithTrace(ctx, veto), r, url, 500)
		if handled != 1 || len(veto.Calls) != 1 {
			return errors.New("retrieval veto did not stop model handler")
		}
		return nil
	})
}
