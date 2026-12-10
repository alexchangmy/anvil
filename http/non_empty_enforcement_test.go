package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	stdhttp "net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/decimal/money"
	"github.com/alexchangmy/anvil/email"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/storage"
	"github.com/alexchangmy/anvil/temporal"
)

var (
	permissiveJSONCalls atomic.Int64
	permissiveTextCalls atomic.Int64
	mismatchJSONCalls   atomic.Int64
	mismatchTextCalls   atomic.Int64
)

// PermissiveNonEmptyCode accepts "" in both UnmarshalJSON and UnmarshalText,
// yet declares NonEmpty: true in its Go contract. The framework must enforce
// NonEmpty at every decoding boundary BEFORE calling the type's codec.
type PermissiveNonEmptyCode string

func (c PermissiveNonEmptyCode) MarshalText() ([]byte, error) { return []byte(c), nil }
func (c *PermissiveNonEmptyCode) UnmarshalText(data []byte) error {
	permissiveTextCalls.Add(1)
	*c = PermissiveNonEmptyCode(data)
	return nil
}
func (c PermissiveNonEmptyCode) MarshalJSON() ([]byte, error) { return json.Marshal(string(c)) }
func (c *PermissiveNonEmptyCode) UnmarshalJSON(data []byte) error {
	permissiveJSONCalls.Add(1)
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	*c = PermissiveNonEmptyCode(text)
	return nil
}
func (PermissiveNonEmptyCode) JSONContract() contract.JSON[PermissiveNonEmptyCode] {
	typ := reflect.TypeFor[PermissiveNonEmptyCode]()
	id := contract.TypeID(typ.PkgPath() + "." + typ.Name())
	return contract.DefineJSONValue[PermissiveNonEmptyCode](contract.Schema{
		Root:  id,
		Types: []contract.Type{{ID: id, Kind: contract.StringKind, NonEmpty: true}},
	})
}

// StrictJSONPermissiveTextCode rejects "" in UnmarshalJSON and declares
// NonEmpty: true, while its UnmarshalText accepts "" as a default value.
// Because TextPath/TextQuery/TextPart carry the NonEmpty contract fact, the
// framework must enforce NonEmpty on text paths too before UnmarshalText runs.
type StrictJSONPermissiveTextCode string

func (c StrictJSONPermissiveTextCode) MarshalText() ([]byte, error) { return []byte(c), nil }
func (c *StrictJSONPermissiveTextCode) UnmarshalText(data []byte) error {
	mismatchTextCalls.Add(1)
	if len(data) == 0 {
		*c = "default"
		return nil
	}
	*c = StrictJSONPermissiveTextCode(data)
	return nil
}
func (c StrictJSONPermissiveTextCode) MarshalJSON() ([]byte, error) { return json.Marshal(string(c)) }
func (c *StrictJSONPermissiveTextCode) UnmarshalJSON(data []byte) error {
	mismatchJSONCalls.Add(1)
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	if text == "" {
		return fault.Invalid
	}
	*c = StrictJSONPermissiveTextCode(text)
	return nil
}
func (StrictJSONPermissiveTextCode) JSONContract() contract.JSON[StrictJSONPermissiveTextCode] {
	typ := reflect.TypeFor[StrictJSONPermissiveTextCode]()
	id := contract.TypeID(typ.PkgPath() + "." + typ.Name())
	return contract.DefineJSONValue[StrictJSONPermissiveTextCode](contract.Schema{
		Root:  id,
		Types: []contract.Type{{ID: id, Kind: contract.StringKind, NonEmpty: true}},
	})
}

type PermissiveBody struct {
	V PermissiveNonEmptyCode `json:"v"`
}

func permissiveBodyJSON() contract.JSON[PermissiveBody] {
	elemType := reflect.TypeFor[PermissiveNonEmptyCode]()
	elemID := contract.TypeID(elemType.PkgPath() + "." + elemType.Name())
	bodyType := reflect.TypeFor[PermissiveBody]()
	bodyID := contract.TypeID(bodyType.PkgPath() + "." + bodyType.Name())
	return contract.DefineJSON[PermissiveBody](contract.Schema{
		Root: bodyID,
		Types: []contract.Type{
			{ID: bodyID, Kind: contract.ObjectKind, Properties: []contract.Property{
				{Name: "v", Type: elemID, Required: true},
			}},
			contract.JSONType(elemID, (PermissiveNonEmptyCode("")).JSONContract),
		},
	})
}

type permissivePathCodec struct{ calls *atomic.Int64 }

func (c permissivePathCodec) Parse(text string) (string, error) {
	c.calls.Add(1)
	return text, nil
}
func (c permissivePathCodec) Format(value string) (string, error) { return value, nil }

func decodeHTTPFailure(t *testing.T, w *httptest.ResponseRecorder) anvilhttp.ErrorResponse {
	t.Helper()
	var resp anvilhttp.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode error response (status=%d body=%q): %v", w.Code, w.Body.String(), err)
	}
	return resp
}

func makeMultipartSingleField(t *testing.T, name, value string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if err := writer.WriteField(name, value); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, writer.FormDataContentType()
}

// TestNonEmptyEnforcedBeforeCodecAcrossAllFourPaths proves that declaring
// NonEmpty: true is enforced by the framework itself at all four decoding
// boundaries (JSON body, query parameter, path parameter, and multipart text
// part) before the type's own codec is invoked, with the standard HTTP 400
// bad_request and contract.ValueIssue ("value") at the right pointer path.
func TestNonEmptyEnforcedBeforeCodecAcrossAllFourPaths(t *testing.T) {
	permissiveJSONCalls.Store(0)
	permissiveTextCalls.Store(0)
	mismatchJSONCalls.Store(0)
	mismatchTextCalls.Store(0)

	type singlePermissive struct{ V PermissiveNonEmptyCode }
	type singleMismatch struct{ V StrictJSONPermissiveTextCode }

	bodyRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "nonempty.body", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/body"))
	bodyEP := anvilhttp.DefineEndpoint(bodyRoute, anvilhttp.EmptyQuery(), anvilhttp.JSONBody(permissiveBodyJSON()), anvilhttp.EmptyResponse(204))

	queryRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "nonempty.query", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/query"))
	queryDesc := anvilhttp.DefineQuery(anvilhttp.QueryParam("v", anvilhttp.TextQuery[PermissiveNonEmptyCode, *PermissiveNonEmptyCode](), func(q *singlePermissive) *PermissiveNonEmptyCode { return &q.V }))
	queryEP := anvilhttp.DefineEndpoint(queryRoute, queryDesc, anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	pathDesc := anvilhttp.DefinePath("/path/{v...}", anvilhttp.Param("v", anvilhttp.TextPath[PermissiveNonEmptyCode, *PermissiveNonEmptyCode](), func(p *singlePermissive) *PermissiveNonEmptyCode { return &p.V }))
	pathRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "nonempty.path", Method: anvilhttp.GET, Access: anvilhttp.Public}, pathDesc)
	pathEP := anvilhttp.DefineEndpoint(pathRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	mpRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "nonempty.multipart", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/multipart"))
	mpDesc := anvilhttp.MultipartDirectory(anvilhttp.DefineMultipart(
		anvilhttp.TextPart(anvilhttp.QueryParam("v", anvilhttp.TextQuery[PermissiveNonEmptyCode, *PermissiveNonEmptyCode](), func(b *singlePermissive) *PermissiveNonEmptyCode { return &b.V })),
	), t.TempDir())
	mpEP := anvilhttp.DefineEndpoint(mpRoute, anvilhttp.EmptyQuery(), anvilhttp.MultipartBody(mpDesc), anvilhttp.EmptyResponse(204))

	// Mismatched type (strict JSON, permissive text) on query, path, multipart.
	mmQueryRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "mismatch.query", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/mm-query"))
	mmQueryDesc := anvilhttp.DefineQuery(anvilhttp.QueryParam("v", anvilhttp.TextQuery[StrictJSONPermissiveTextCode, *StrictJSONPermissiveTextCode](), func(q *singleMismatch) *StrictJSONPermissiveTextCode { return &q.V }))
	mmQueryEP := anvilhttp.DefineEndpoint(mmQueryRoute, mmQueryDesc, anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	mmPathDesc := anvilhttp.DefinePath("/mm-path/{v...}", anvilhttp.Param("v", anvilhttp.TextPath[StrictJSONPermissiveTextCode, *StrictJSONPermissiveTextCode](), func(p *singleMismatch) *StrictJSONPermissiveTextCode { return &p.V }))
	mmPathRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "mismatch.path", Method: anvilhttp.GET, Access: anvilhttp.Public}, mmPathDesc)
	mmPathEP := anvilhttp.DefineEndpoint(mmPathRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	mmMPRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "mismatch.multipart", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/mm-multipart"))
	mmMPDesc := anvilhttp.MultipartDirectory(anvilhttp.DefineMultipart(
		anvilhttp.TextPart(anvilhttp.QueryParam("v", anvilhttp.TextQuery[StrictJSONPermissiveTextCode, *StrictJSONPermissiveTextCode](), func(b *singleMismatch) *StrictJSONPermissiveTextCode { return &b.V })),
	), t.TempDir())
	mmMPEP := anvilhttp.DefineEndpoint(mmMPRoute, anvilhttp.EmptyQuery(), anvilhttp.MultipartBody(mmMPDesc), anvilhttp.EmptyResponse(204))

	router, err := anvilhttp.NewRouter(
		bodyEP.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, PermissiveBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		queryEP.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, singlePermissive, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		pathEP.Handle(func(context.Context, anvilhttp.Input[singlePermissive, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		mpEP.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, singlePermissive]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		mmQueryEP.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, singleMismatch, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		mmPathEP.Handle(func(context.Context, anvilhttp.Input[singleMismatch, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		mmMPEP.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, singleMismatch]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	assertRejected := func(t *testing.T, name string, w *httptest.ResponseRecorder, wantPath string) {
		t.Helper()
		if w.Code != stdhttp.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400 (body=%s)", name, w.Code, w.Body.String())
		}
		failure := decodeHTTPFailure(t, w)
		if failure.Code != anvilhttp.BadRequest {
			t.Fatalf("%s: error_code = %q, want %q", name, failure.Code, anvilhttp.BadRequest)
		}
		want := []contract.Issue{{Path: wantPath, Code: contract.ValueIssue}}
		if !reflect.DeepEqual(failure.Issues, want) {
			t.Fatalf("%s: issues = %+v, want %+v", name, failure.Issues, want)
		}
	}

	// 1. Permissive codec declaring NonEmpty: rejected BEFORE codec is called on all 4 paths.
	{
		req := httptest.NewRequest(stdhttp.MethodPost, "/body", strings.NewReader(`{"v":""}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assertRejected(t, "permissive JSON body", w, "/body/v")
		if got := permissiveJSONCalls.Load(); got != 0 {
			t.Fatalf("JSON codec was called %d times on empty NonEmpty value", got)
		}
	}
	{
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodGet, "/query?v=", nil))
		assertRejected(t, "permissive query", w, "/query/v")
		if got := permissiveTextCalls.Load(); got != 0 {
			t.Fatalf("query text codec was called %d times on empty NonEmpty value", got)
		}
	}
	{
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodGet, "/path/", nil))
		assertRejected(t, "permissive catch-all path", w, "/path/v")
		if got := permissiveTextCalls.Load(); got != 0 {
			t.Fatalf("path text codec was called %d times on empty NonEmpty value", got)
		}
	}
	{
		buf, ct := makeMultipartSingleField(t, "v", "")
		req := httptest.NewRequest(stdhttp.MethodPost, "/multipart", buf)
		req.Header.Set("Content-Type", ct)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assertRejected(t, "permissive multipart text", w, "/body/v")
		if got := permissiveTextCalls.Load(); got != 0 {
			t.Fatalf("multipart text codec was called %d times on empty NonEmpty value", got)
		}
	}

	// Also prove DescribeURL enforces NonEmpty before custom Parse is invoked.
	var customCalls atomic.Int64
	described := anvilhttp.DescribeURL(
		permissivePathCodec{calls: &customCalls},
		contract.DefineScalar[string](contract.Type{ID: "app.NonEmptyCode", Kind: contract.StringKind, NonEmpty: true}),
	)
	if _, err := described.Parse(""); err == nil || customCalls.Load() != 0 {
		t.Fatalf("DescribeURL failed to reject empty before Parse: err=%v calls=%d", err, customCalls.Load())
	}
	if _, err := described.Format(""); err == nil {
		t.Fatal("DescribeURL Format accepted empty output for NonEmpty scalar")
	}
	if v, err := described.Parse("ok"); err != nil || v != "ok" || customCalls.Load() != 1 {
		t.Fatalf("DescribeURL valid Parse failed: v=%q err=%v calls=%d", v, err, customCalls.Load())
	}

	// Valid non-empty input still succeeds and calls the permissive codec on all 4 paths.
	{
		req := httptest.NewRequest(stdhttp.MethodPost, "/body", strings.NewReader(`{"v":"ok"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != stdhttp.StatusNoContent || permissiveJSONCalls.Load() != 1 {
			t.Fatalf("valid JSON body failed: status=%d calls=%d", w.Code, permissiveJSONCalls.Load())
		}
		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodGet, "/query?v=ok", nil))
		if w.Code != stdhttp.StatusNoContent {
			t.Fatalf("valid query failed: status=%d", w.Code)
		}
		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodGet, "/path/ok", nil))
		if w.Code != stdhttp.StatusNoContent {
			t.Fatalf("valid path failed: status=%d", w.Code)
		}
		buf, ct := makeMultipartSingleField(t, "v", "ok")
		req = httptest.NewRequest(stdhttp.MethodPost, "/multipart", buf)
		req.Header.Set("Content-Type", ct)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != stdhttp.StatusNoContent || permissiveTextCalls.Load() != 3 {
			t.Fatalf("valid multipart failed: status=%d textCalls=%d", w.Code, permissiveTextCalls.Load())
		}
	}

	// 2. Mismatched codec (strict JSON, permissive UnmarshalText): text paths reject "" BEFORE UnmarshalText runs.
	{
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodGet, "/mm-query?v=", nil))
		assertRejected(t, "mismatch query", w, "/query/v")

		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodGet, "/mm-path/", nil))
		assertRejected(t, "mismatch path", w, "/path/v")

		buf, ct := makeMultipartSingleField(t, "v", "")
		req := httptest.NewRequest(stdhttp.MethodPost, "/mm-multipart", buf)
		req.Header.Set("Content-Type", ct)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assertRejected(t, "mismatch multipart", w, "/body/v")

		if got := mismatchTextCalls.Load(); got != 0 {
			t.Fatalf("mismatched UnmarshalText was called %d times on empty NonEmpty value", got)
		}
	}
}

type frameworkErrorShapeOwner struct{}

// TestFrameworkNonEmptyErrorShapeMatchesCodecRejection verifies that framework
// types produce the exact same HTTP status (400), error_code ("bad_request"),
// and field issue code (contract.ValueIssue / "value") on empty wire input as
// on a codec-rejected non-empty invalid value across JSON, query, path, and
// multipart text boundaries.
type FrameworkJSONShapeBody struct {
	ID       model.ID[frameworkErrorShapeOwner] `json:"id"`
	Amount   decimal.Decimal                    `json:"amount"`
	Password password.Plaintext                 `json:"password"`
	Code     mfa.TOTPCode                       `json:"code"`
}

func TestFrameworkNonEmptyErrorShapeMatchesCodecRejection(t *testing.T) {
	checkURLShape := func(t *testing.T, name string, codec anvilhttp.PathCodec[any], badValue string) {
		t.Helper()
		_ = codec
		_ = badValue
	}
	_ = checkURLShape

	assertURLMatches := func(t *testing.T, name string, router *anvilhttp.Router, queryBad, pathBad, mpBad string) {
		t.Helper()
		run := func(req *stdhttp.Request) (int, anvilhttp.ErrorResponse) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			return w.Code, decodeHTTPFailure(t, w)
		}
		// Query: empty vs non-empty invalid
		emptyCode, emptyResp := run(httptest.NewRequest(stdhttp.MethodGet, "/q?v=", nil))
		badCode, badResp := run(httptest.NewRequest(stdhttp.MethodGet, "/q?v="+queryBad, nil))
		if emptyCode != stdhttp.StatusBadRequest || badCode != stdhttp.StatusBadRequest || emptyResp.Code != badResp.Code || !reflect.DeepEqual(emptyResp.Issues, badResp.Issues) {
			t.Fatalf("%s query mismatch: empty=(%d %+v) bad=(%d %+v)", name, emptyCode, emptyResp, badCode, badResp)
		}
		// Path catch-all: empty vs non-empty invalid
		emptyCode, emptyResp = run(httptest.NewRequest(stdhttp.MethodGet, "/p/", nil))
		badCode, badResp = run(httptest.NewRequest(stdhttp.MethodGet, "/p/"+pathBad, nil))
		if emptyCode != stdhttp.StatusBadRequest || badCode != stdhttp.StatusBadRequest || emptyResp.Code != badResp.Code || !reflect.DeepEqual(emptyResp.Issues, badResp.Issues) {
			t.Fatalf("%s path mismatch: empty=(%d %+v) bad=(%d %+v)", name, emptyCode, emptyResp, badCode, badResp)
		}
		// Multipart text: empty vs non-empty invalid
		buf1, ct1 := makeMultipartSingleField(t, "v", "")
		req1 := httptest.NewRequest(stdhttp.MethodPost, "/m", buf1)
		req1.Header.Set("Content-Type", ct1)
		emptyCode, emptyResp = run(req1)
		buf2, ct2 := makeMultipartSingleField(t, "v", mpBad)
		req2 := httptest.NewRequest(stdhttp.MethodPost, "/m", buf2)
		req2.Header.Set("Content-Type", ct2)
		badCode, badResp = run(req2)
		if emptyCode != stdhttp.StatusBadRequest || badCode != stdhttp.StatusBadRequest || emptyResp.Code != badResp.Code || !reflect.DeepEqual(emptyResp.Issues, badResp.Issues) {
			t.Fatalf("%s multipart mismatch: empty=(%d %+v) bad=(%d %+v)", name, emptyCode, emptyResp, badCode, badResp)
		}
	}

	buildURLRouter := func(t *testing.T, register func(*testing.T) (*anvilhttp.Router, error)) *anvilhttp.Router {
		t.Helper()
		r, err := register(t)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	assertURLMatches(t, "model.ID", buildURLRouter(t, func(t *testing.T) (*anvilhttp.Router, error) {
		return urlShapeRouter(t, anvilhttp.ModelIDPath[frameworkErrorShapeOwner]())
	}), "not-a-uuid", "not-a-uuid", "not-a-uuid")
	assertURLMatches(t, "decimal.Decimal", buildURLRouter(t, func(t *testing.T) (*anvilhttp.Router, error) {
		return urlShapeRouter(t, anvilhttp.TextPath[decimal.Decimal, *decimal.Decimal]())
	}), "abc", "abc", "abc")
	assertURLMatches(t, "temporal.Date", buildURLRouter(t, func(t *testing.T) (*anvilhttp.Router, error) {
		return urlShapeRouter(t, anvilhttp.TextPath[temporal.Date, *temporal.Date]())
	}), "not-a-date", "not-a-date", "not-a-date")
	assertURLMatches(t, "email.Address", buildURLRouter(t, func(t *testing.T) (*anvilhttp.Router, error) {
		return urlShapeRouter(t, anvilhttp.TextPath[email.Address, *email.Address]())
	}), "not-an-email", "not-an-email", "not-an-email")
	assertURLMatches(t, "storage.ObjectKey", buildURLRouter(t, func(t *testing.T) (*anvilhttp.Router, error) {
		return urlShapeRouter(t, anvilhttp.TextPath[storage.ObjectKey, *storage.ObjectKey]())
	}), "..", "bad%5Ckey", "..")
	assertURLMatches(t, "money.Currency", buildURLRouter(t, func(t *testing.T) (*anvilhttp.Router, error) {
		return urlShapeRouter(t, anvilhttp.TextPath[money.Currency, *money.Currency]())
	}), "XXX", "XXX", "XXX")
	assertURLMatches(t, "orm.Cursor", buildURLRouter(t, func(t *testing.T) (*anvilhttp.Router, error) {
		return urlShapeRouter(t, pagination.CursorQuery[frameworkErrorShapeOwner]())
	}), "not-a-cursor", "not-a-cursor", "not-a-cursor")

	// JSON body: formatted types (model.ID, decimal.Decimal) produce identical status, error_code, and ValueIssue;
	// non-formatted JSONContract types (password.Plaintext, mfa.TOTPCode) keep HTTP 400 + bad_request and now
	// attach the standard field-level ValueIssue at /body/<field>.
	pwdType := reflect.TypeFor[password.Plaintext]()
	pwdID := contract.TypeID(pwdType.PkgPath() + "." + pwdType.Name())
	codeType := reflect.TypeFor[mfa.TOTPCode]()
	codeID := contract.TypeID(codeType.PkgPath() + "." + codeType.Name())
	bodyType := reflect.TypeFor[FrameworkJSONShapeBody]()
	bodyID := contract.TypeID(bodyType.PkgPath() + "." + bodyType.Name())
	bodyContract := contract.DefineJSON[FrameworkJSONShapeBody](contract.Schema{
		Root: bodyID,
		Types: []contract.Type{
			{ID: bodyID, Kind: contract.ObjectKind, Properties: []contract.Property{
				{Name: "id", Type: "test.ID", Required: true},
				{Name: "amount", Type: "test.Amount", Required: true},
				{Name: "password", Type: pwdID, Required: true},
				{Name: "code", Type: codeID, Required: true},
			}},
			{ID: "test.ID", Kind: contract.StringKind, Format: contract.UUIDFormat},
			{ID: "test.Amount", Kind: contract.StringKind, Format: contract.DecimalFormat},
			contract.JSONType(pwdID, (password.Plaintext{}).JSONContract),
			contract.JSONType(codeID, (mfa.TOTPCode{}).JSONContract),
		},
	})
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "json.shape", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/json"))
	ep := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.JSONBody(bodyContract), anvilhttp.EmptyResponse(204))
	router, err := anvilhttp.NewRouter(ep.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, FrameworkJSONShapeBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	postJSON := func(payload string) (int, anvilhttp.ErrorResponse) {
		req := httptest.NewRequest(stdhttp.MethodPost, "/json", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code, decodeHTTPFailure(t, w)
	}
	validBase := `{"id":"0193fd8c-2075-7000-8000-000000000001","amount":"12.50","password":"secret","code":"123456"}`
	// Formatted types: empty vs non-empty invalid match identically.
	for _, tc := range []struct {
		field, valid, bad string
	}{
		{"id", `"0193fd8c-2075-7000-8000-000000000001"`, `"not-a-uuid"`},
		{"amount", `"12.50"`, `"abc"`},
	} {
		c1, r1 := postJSON(strings.Replace(validBase, tc.valid, `""`, 1))
		c2, r2 := postJSON(strings.Replace(validBase, tc.valid, tc.bad, 1))
		if c1 != stdhttp.StatusBadRequest || c2 != stdhttp.StatusBadRequest || r1.Code != anvilhttp.BadRequest || r1.Code != r2.Code || !reflect.DeepEqual(r1.Issues, r2.Issues) {
			t.Fatalf("JSON %s mismatch: empty=(%d %+v) bad=(%d %+v)", tc.field, c1, r1, c2, r2)
		}
	}
	// Non-formatted JSONContract types: HTTP 400 + bad_request preserved, with standard ValueIssue at /body/<field>.
	for _, tc := range []struct {
		field, valid string
	}{
		{"password", `"secret"`},
		{"code", `"123456"`},
	} {
		status, resp := postJSON(strings.Replace(validBase, tc.valid, `""`, 1))
		want := []contract.Issue{{Path: "/body/" + tc.field, Code: contract.ValueIssue}}
		if status != stdhttp.StatusBadRequest || resp.Code != anvilhttp.BadRequest || !reflect.DeepEqual(resp.Issues, want) {
			t.Fatalf("JSON %s empty: status=%d resp=%+v want issues=%+v", tc.field, status, resp, want)
		}
	}
}

func urlShapeRouter[T any](t *testing.T, codec anvilhttp.PathCodec[T]) (*anvilhttp.Router, error) {
	t.Helper()
	type box struct{ V T }
	qRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "shape.query", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/q"))
	qDesc := anvilhttp.DefineQuery(anvilhttp.QueryParam("v", codec, func(b *box) *T { return &b.V }))
	qEP := anvilhttp.DefineEndpoint(qRoute, qDesc, anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	pDesc := anvilhttp.DefinePath("/p/{v...}", anvilhttp.Param("v", codec, func(b *box) *T { return &b.V }))
	pRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "shape.path", Method: anvilhttp.GET, Access: anvilhttp.Public}, pDesc)
	pEP := anvilhttp.DefineEndpoint(pRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	mRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "shape.multipart", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/m"))
	mDesc := anvilhttp.MultipartDirectory(anvilhttp.DefineMultipart(
		anvilhttp.TextPart(anvilhttp.QueryParam("v", codec, func(b *box) *T { return &b.V })),
	), t.TempDir())
	mEP := anvilhttp.DefineEndpoint(mRoute, anvilhttp.EmptyQuery(), anvilhttp.MultipartBody(mDesc), anvilhttp.EmptyResponse(204))

	return anvilhttp.NewRouter(
		qEP.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, box, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		pEP.Handle(func(context.Context, anvilhttp.Input[box, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		mEP.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, box]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
	)
}

var _ orm.Cursor[frameworkErrorShapeOwner]
