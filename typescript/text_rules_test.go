package typescript

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// The server and the generated client must decide the same for text that shows
// nothing and for text with NUL, whichever Unicode version the browser has.
func TestClientTextRulesDecideAsGoDoes(t *testing.T) {
	type input struct{ Text, Same value.Optional[string] }
	text := func(q input) value.Optional[string] { return q.Text }
	query := anvilhttp.DefineQuery(
		anvilhttp.OptionalQueryParam("text", anvilhttp.StringQuery[string](), func(q *input) *value.Optional[string] { return &q.Text }),
		anvilhttp.OptionalQueryParam("same", anvilhttp.StringQuery[string](), func(q *input) *value.Optional[string] { return &q.Same }),
	)
	fields := []validation.Rule[string]{
		validation.NonBlank[string](), validation.NonEmpty[string](), validation.Empty[string](), validation.MinLength[string](1), validation.MaxLength[string](20),
		validation.MaxBytes[string](80), validation.StartsWith("a"), validation.EndsWith("b"), validation.OneOf("ab"), validation.NotOneOf("other"),
	}
	rules := []validation.Rule[input]{
		validation.Rules(validation.DefineField("text", text), validation.Required[string](), validation.Prohibited[string]()),
		validation.Compare(validation.DefineField("text", func(q input) string { v, _ := q.Text.Get(); return v }), validation.DefineField("same", func(q input) string { v, _ := q.Same.Get(); return v }), validation.Same[string]()),
	}
	for _, rule := range fields {
		rules = append(rules, validation.Rules(validation.DefineField("text", text), validation.Optional(rule)))
	}
	rule := validation.All(rules...)
	endpoint := anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "texts", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/texts")), query, anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	router, err := anvilhttp.NewRouter(anvilhttp.ValidateQuery(endpoint, rule).Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, input, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	source, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router})
	if err != nil {
		t.Fatal(err)
	}
	output, err := Render(source)
	if err != nil {
		t.Fatal(err)
	}
	type sample struct {
		Text  string   `json:"text"`
		Codes []string `json:"codes"`
	}
	var samples []sample
	for _, text := range []string{
		"", " ", "ab", "a\x00b", "\x00", "\u200b", " \u200e\u00a0", "\ufeff", "\u00ad", "\u034f", "\u061c", "\u1160", "\u17b4", "\u180e", "\u2065", "\u206f", "\u2800", "\u3164", "\ufe0f", "\uffa0", "\ufff0",
		"\U0001bca0", "\U0001d173", "\U000e0001", "\U000e0fff", "\u200b.", "\u2801", "\U000e1000", "\u2764\ufe0f", "\U0001f469\u200d\U0001f467", "\u0645\u06cc\u200c\u062e", "\u0915\u094d\u200d\u0937",
	} {
		item := sample{Text: text, Codes: []string{}}
		err := validation.Check(rule, t.Context(), input{Text: value.Set(text), Same: value.Set(text)}, validation.DefaultLimits())
		if rejected := (*validation.Errors)(nil); errors.As(err, &rejected) {
			for _, issue := range rejected.Issues() {
				item.Codes = append(item.Codes, string(issue.Code))
			}
		} else if err != nil {
			t.Fatal(err)
		}
		samples = append(samples, item)
	}
	if len(samples[2].Codes) != 2 || len(samples[3].Codes) < 10 {
		t.Fatalf("samples do not separate ordinary text from NUL: %+v", samples[2:4])
	}
	data, err := json.Marshal(samples)
	if err != nil {
		t.Fatal(err)
	}
	runReleaseTypeScript(t, output, strings.ReplaceAll(`
for (const { text, codes } of SAMPLES) {
  const report = sdk.validateRequest("texts", { query: { text, same: text } });
  assert.equal(report.complete, true);
  assert.deepEqual(report.issues.map(issue => issue.code), codes, JSON.stringify(text));
}
`, "SAMPLES", string(data)))
}
