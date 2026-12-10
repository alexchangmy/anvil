package generate

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

const querySource = `package sample
import (
 anvilhttp "github.com/alexchangmy/anvil/http"
 "github.com/alexchangmy/anvil/model"
 "github.com/alexchangmy/anvil/value"
 "github.com/alexchangmy/anvil/decimal"
 "github.com/alexchangmy/anvil/temporal"
)
type Member struct{}
type query uint16
type Flag bool
//anvil:enum
type State string
const Active State = "active"
type States []State
type MemberID = model.ID[Member]
//anvil:query
type SearchInput struct {
 Member MemberID ` + "`query:\"user\"`" + `
 Term value.Optional[string] ` + "`query:\"q\"`" + `
 Page value.Optional[query]
 Active value.Optional[Flag]
 States States ` + "`query:\"state\"`" + `
 Date value.Optional[temporal.Date]
 Amount value.Optional[decimal.Decimal]
 Ignored map[string]any ` + "`query:\"-\"`" + `
}
//anvil:query
type EmptyInput struct{}
var SearchParameters = SearchInputDescriptor()
func Parameters() anvilhttp.Query[SearchInput] { return SearchInputDescriptor() }
`

func TestFreshQueryGenerationAndRuntime(t *testing.T) {
	dir := fixture(t, querySource)
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("fresh query stale check: %v", err)
	}
	if len(generatedSnapshot(t, dir)) != 0 {
		t.Fatal("check published output")
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	first := generatedSnapshot(t, dir)
	output := first["search_input_anvil.gen.go"]
	for _, want := range []string{
		"//\n// Example: SearchInputDescriptor()\nfunc SearchInputDescriptor()",
		"func SearchInputDescriptor()", "Query[SearchInput]", "ModelIDQuery[Member]", "StringQuery[string]",
		"IntegerQuery[query]", "BoolQuery[Flag]", "EnumQuery[State, *State]", "TextQuery[temporal.Date, *temporal.Date]",
		"TextQuery[decimal.Decimal, *decimal.Decimal]", "OptionalQueryParam[SearchInput, string]", "RepeatedQueryParam[SearchInput, State, States]", "query1 *SearchInput",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("query output missing %q:\n%s", want, output)
		}
	}
	for _, unwanted := range []string{"Ignored", "Draft", dir} {
		if strings.Contains(output, unwanted) {
			t.Fatalf("query output acquired %q", unwanted)
		}
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, generatedSnapshot(t, dir)) {
		t.Fatal("query output is not deterministic")
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "query_runtime_test.go", `package sample_test
import (
 "context"
 "errors"
 "testing"
 sample "anvil.test/generator"
 anvilhttp "github.com/alexchangmy/anvil/http"
)
func TestPublicQuery(t *testing.T) {
 limits:=anvilhttp.QueryLimits{Bytes:4096,Pairs:64,Issues:8}
 descriptor:=sample.SearchInputDescriptor()
 metadata,metadataErr:=anvilhttp.QueryParameters(descriptor);if metadataErr!=nil{t.Fatal(metadataErr)}
 seenEnum:=false
 for _,parameter:=range metadata {
  if parameter.Scalar==nil{t.Fatal("fresh query scalar missing",parameter.Name)}
  if parameter.Name=="state" {seenEnum=true;if !parameter.Repeated || parameter.Scalar.Syntax!=anvilhttp.EnumURLSyntax || len(parameter.Scalar.Value.Cases)!=1{t.Fatal("fresh repeated enum metadata missing")}}
 }
 if !seenEnum{t.Fatal("fresh enum field missing")}
 raw:="user=0193fd8c-2075-7000-8000-000000000001&q=Jane+Doe%2B&page=0&active=false&state=active&state=active&date=2024-02-29&amount=12345678901234567890.001"
 input,err:=anvilhttp.DecodeQuery(descriptor,context.Background(),raw,limits);if err!=nil{t.Fatal(err)}
 text,present:=input.Term.Get();if !present || text!="Jane Doe+"{t.Fatal("query text lost")}
 page,present:=input.Page.Get();if !present || page!=0{t.Fatal("present zero lost")}
 active,present:=input.Active.Get();if !present || bool(active){t.Fatal("present false lost")}
 amount,present:=input.Amount.Get();if !present || amount.String()!="12345678901234567890.001"{t.Fatal("decimal lost precision")}
 date,present:=input.Date.Get();if !present || date.String()!="2024-02-29"{t.Fatal("date changed")}
 if len(input.States)!=2 || input.States[0]!=sample.Active || input.States[1]!=sample.Active{t.Fatal("typed list changed")}
 encoded,err:=anvilhttp.EncodeQuery(descriptor,context.Background(),input,limits);if err!=nil{t.Fatal(err)}
 again,err:=anvilhttp.DecodeQuery(descriptor,context.Background(),encoded,limits);if err!=nil || again.Member!=input.Member{t.Fatal("query round trip failed")}
 input.States=sample.States{sample.State("undeclared")};if _,err:=anvilhttp.EncodeQuery(descriptor,context.Background(),input,limits);err==nil{t.Fatal("enum output bypassed membership")}
 _,err=anvilhttp.DecodeQuery(descriptor,context.Background(),"state=undeclared&user="+input.Member.String(),limits)
 var failure *anvilhttp.QueryError
 if !errors.As(err,&failure) || failure.Issues()[0].Path!="/state/0"{t.Fatalf("enum input issue: %v",err)}
 empty:=sample.EmptyInputDescriptor();if _,err:=anvilhttp.DecodeQuery(empty,context.Background(),"",limits);err!=nil{t.Fatal(err)}
 if _,err:=anvilhttp.DecodeQuery(empty,context.Background(),"unknown=value",limits);err==nil{t.Fatal("empty query accepted undeclared field")}
}
`)
	command := exec.CommandContext(t.Context(), "go", "test", "-race", ".")
	command.Dir = dir
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated query consumer failed: %v\n%s", err, output)
	}
}

func TestInvalidQueryDeclarationsDoNotPublish(t *testing.T) {
	fixtures := newRejectionFixtures(t)
	for name, source := range map[string]string{
		"options":            "//anvil:query source=query\ntype Input struct{}",
		"nonstruct":          "//anvil:query\ntype Input string",
		"unexported":         "//anvil:query\ntype Input struct{ field string }",
		"embedded":           "type Field struct{}\n//anvil:query\ntype Input struct{ Field }",
		"pointer":            "//anvil:query\ntype Input struct{ Field *string }",
		"pointer-optional":   "import \"github.com/alexchangmy/anvil/value\"\n//anvil:query\ntype Input struct{ Field *value.Optional[string] }",
		"optional-pointer":   "import \"github.com/alexchangmy/anvil/value\"\n//anvil:query\ntype Input struct{ Field value.Optional[*string] }",
		"nullable":           "import \"github.com/alexchangmy/anvil/value\"\n//anvil:query\ntype Input struct{ Field value.Nullable[string] }",
		"optional-nullable":  "import \"github.com/alexchangmy/anvil/value\"\n//anvil:query\ntype Input struct{ Field value.Optional[value.Nullable[string]] }",
		"optional-list":      "import \"github.com/alexchangmy/anvil/value\"\n//anvil:query\ntype Input struct{ Field value.Optional[[]string] }",
		"nested-optional":    "import \"github.com/alexchangmy/anvil/value\"\n//anvil:query\ntype Input struct{ Field value.Optional[value.Optional[string]] }",
		"list-nullable":      "import \"github.com/alexchangmy/anvil/value\"\n//anvil:query\ntype Input struct{ Field []value.Nullable[string] }",
		"interface":          "//anvil:query\ntype Input struct{ Field any }",
		"map":                "//anvil:query\ntype Input struct{ Field map[string]string }",
		"nested-list":        "//anvil:query\ntype Input struct{ Field [][]string }",
		"empty-name":         "//anvil:query\ntype Input struct{ Field string `query:\"\"` }",
		"bad-name":           "//anvil:query\ntype Input struct{ Field string `query:\"q&x\"` }",
		"tag-options":        "//anvil:query\ntype Input struct{ Field string `query:\"q,omitempty\"` }",
		"duplicate-name":     "//anvil:query\ntype Input struct{ First string `query:\"q\"`; Second string `query:\"q\"` }",
		"duplicate-tag":      "//anvil:query\ntype Input struct{ Field string `query:\"q\" query:\"x\"` }",
		"persistence-tag":    "//anvil:query\ntype Input struct{ Field string `anvil:\"column=q\"` }",
		"path-tag":           "//anvil:query\ntype Input struct{ Field string `path:\"q\"` }",
		"partial-codec":      "type Token string\nfunc(Token)MarshalText()([]byte,error){return nil,nil}\n//anvil:query\ntype Input struct{ Field Token }",
		"wrong-codec":        "type Token string\nfunc(Token)MarshalText()string{return \"\"}\n//anvil:query\ntype Input struct{ Field Token }",
		"partial-list-codec": "type Tokens []string\nfunc(Tokens)MarshalText()([]byte,error){return nil,nil}\n//anvil:query\ntype Input struct{ Field Tokens }",
		"symbol":             "//anvil:query\ntype Input struct{}\nfunc InputDescriptor(){}",
		"generic":            "//anvil:query\ntype Input[T any] struct{ Field T }",
		"alias":              "//anvil:query\ntype Input = struct{ Field string }",
	} {
		t.Run(name, func(t *testing.T) {
			dir := fixtures.fixture(t, "package sample\n"+source)
			if _, err := generateFixture(t.Context(), Options{Dir: dir}); err == nil {
				t.Fatal("invalid query generated")
			}
			if len(generatedSnapshot(t, dir)) != 0 {
				t.Fatal("invalid query published output")
			}
		})
	}
}

func TestQueryFormTagsPreserveGeneratedOutput(t *testing.T) {
	source := "package sample\n//anvil:query\ntype Input struct { Search string `query:\"q\"`; Inferred string; Ignored map[string]any `query:\"-\"` }\n"
	dir := fixture(t, source)
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	want := generatedSnapshot(t, dir)["input_anvil.gen.go"]
	for _, tags := range []string{"form:\"search\"", "form:\"-\""} {
		t.Run(tags, func(t *testing.T) {
			tagged := strings.ReplaceAll(source, "`query:", "`"+tags+" query:")
			tagged = strings.Replace(tagged, "Inferred string", "Inferred string `"+tags+"`", 1)
			write(t, dir, "models.go", tagged)
			if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
				t.Fatal(err)
			}
			if got := generatedSnapshot(t, dir)["input_anvil.gen.go"]; got != want {
				t.Fatalf("form tags changed query output:\n%s", got)
			}
		})
	}
}

func TestQueryFieldChangesProduceStaleOutput(t *testing.T) {
	dir := fixture(t, "package sample\n//anvil:query\ntype Input struct{ Field string }")
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	before := generatedSnapshot(t, dir)
	write(t, dir, "models.go", "package sample\n//anvil:query\ntype Input struct{ Renamed []string `query:\"filter[field]\"` }")
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("changed query was not stale: %v", err)
	}
	if !reflect.DeepEqual(before, generatedSnapshot(t, dir)) {
		t.Fatal("stale check changed output")
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	output := generatedSnapshot(t, dir)["input_anvil.gen.go"]
	if !strings.Contains(output, "RepeatedQueryParam") || !strings.Contains(output, ".Renamed") || !strings.Contains(output, "filter[field]") {
		t.Fatal("query changes did not reach generated bindings")
	}
}

func TestQueryCustomTextCodecTakesPrecedence(t *testing.T) {
	dir := fixture(t, `package sample
import "github.com/alexchangmy/anvil/value"
type Token[S ~string] struct{ Value S }
func(v Token[S])MarshalText()([]byte,error){_ = InputDescriptor;return []byte(v.Value),nil}
func(v *Token[S])UnmarshalText(data []byte)error{v.Value=S(data);return nil}
type Alias = Token[string]
type Packed []string
func(v Packed)MarshalText()([]byte,error){return nil,nil}
func(v *Packed)UnmarshalText([]byte)error{return nil}
//anvil:query
type Input struct { Token Alias; Packed Packed; Optional value.Optional[Packed]; Tokens []Alias }
`)
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	output := generatedSnapshot(t, dir)["input_anvil.gen.go"]
	for _, want := range []string{"TextQuery[Alias, *Alias]", "QueryParam[Input, Packed]", "OptionalQueryParam[Input, Packed]", "RepeatedQueryParam[Input, Alias, []Alias]"} {
		if !strings.Contains(output, want) {
			t.Fatalf("custom text contract was not retained: %s", want)
		}
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err != nil {
		t.Fatal(err)
	}
}
