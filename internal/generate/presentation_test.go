package generate

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/contract"
)

const presentationSource = `package sample
import (
 "github.com/alexchangmy/anvil/decimal"
 "github.com/alexchangmy/anvil/value"
 anvilhttp "github.com/alexchangmy/anvil/http"
)
type Detail struct {
 Budget value.Optional[value.Nullable[decimal.Decimal]] ` + "`json:\"budget,omitzero\" client:\"kind=money,label=fields.budget,help=help.budget\"`" + `
 Private string ` + "`json:\"-\" client:\"label=private.canary\"`" + `
}
//anvil:dto
type Input struct { Detail; Children []Detail ` + "`json:\"children\"`" + ` }
//anvil:query
type Search struct { Email string ` + "`query:\"email\" client:\"kind=email,label=fields.email\"`" + ` }
//anvil:path pattern=/users/{name}
type Path struct { Name string ` + "`client:\"label=fields.name\"`" + ` }
//anvil:form
type Form struct { Body string ` + "`form:\"body\" client:\"kind=multiline\"`" + ` }
//anvil:multipart
type Upload struct {
 File anvilhttp.UploadedFile ` + "`form:\"file\" client:\"kind=file,label=fields.file\"`" + `
 Title string ` + "`form:\"title\" client:\"kind=text\"`" + `
 Detail Detail ` + "`form:\"detail,json\" client:\"label=fields.detail\"`" + `
}
`

func TestPresentationGenerationAndTransportOwnership(t *testing.T) {
	dir := fixture(t, presentationSource)
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	first := generatedSnapshot(t, dir)
	for _, name := range []string{"input_anvil.gen.go", "search_anvil.gen.go", "path_anvil.gen.go", "form_anvil.gen.go", "upload_anvil.gen.go"} {
		if !strings.Contains(first[name], "Presentation") || strings.Contains(first[name], "private.canary") {
			t.Fatal("missing or private presentation", name)
		}
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, generatedSnapshot(t, dir)) {
		t.Fatal("nondeterministic presentation")
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "presentation_runtime_test.go", `package sample
import ("testing";anvilhttp "github.com/alexchangmy/anvil/http")
func TestDescriptors(t *testing.T) {
 if err:=InputJSON().Validate();err!=nil{t.Fatal(err)}
 if err:=anvilhttp.ValidateQueryDescriptor(SearchDescriptor());err!=nil{t.Fatal(err)}
 if _,err:=anvilhttp.PathParameters(PathDescriptor());err!=nil{t.Fatal(err)}
 if err:=anvilhttp.ValidateQueryDescriptor(FormDescriptor());err!=nil{t.Fatal(err)}
 if _,err:=anvilhttp.InspectMultipart(UploadDescriptor());err!=nil{t.Fatal(err)}
}
`)
	command := exec.CommandContext(t.Context(), "go", "test", "-mod=mod", "./...")
	command.Dir = dir
	if data, err := command.CombinedOutput(); err != nil {
		t.Fatalf("presentation consumer: %v\n%s", err, data)
	}
}

func TestPresentationGenerationRejectsInvalidDeclarations(t *testing.T) {
	for _, tag := range []string{"kind=unknown", "kind=money", "kind=file", "kind=email,kind=url", "label=bad key", "default=secret", "help=" + strings.Repeat("a", contract.MaxPresentationKeyBytes+1)} {
		t.Run(tag[:min(len(tag), 32)], func(t *testing.T) {
			source := "package sample\n//anvil:dto\ntype Input struct { Value string `json:\"value\" client:\"" + tag + "\"` }\n"
			dir := fixture(t, source)
			if _, err := generateFixture(t.Context(), Options{Dir: dir}); err == nil || !strings.Contains(err.Error(), "presentation") {
				t.Fatal("invalid presentation accepted", err)
			}
			if len(generatedSnapshot(t, dir)) != 0 {
				t.Fatal("invalid declaration published files")
			}
		})
	}
}

// Contradictions generation can see are source diagnostics, not late
// registration failures: plain transport scalars and declared enums.
func TestPresentationGenerationRejectsCodecContradictions(t *testing.T) {
	const enum = "//anvil:enum\ntype Mode string\nconst Live Mode = \"live\"\n"
	for name, test := range map[string]struct{ source, message string }{
		"path integer":   {"//anvil:path pattern=/items/{key}\ntype ItemPath struct { Key int64 `client:\"kind=email\"` }\n", "contradicts its field codec"},
		"query integer":  {"//anvil:query\ntype Search struct { Page int `query:\"page\" client:\"kind=text\"` }\n", "contradicts its field codec"},
		"repeated query": {"//anvil:query\ntype Search struct { Pages []int `query:\"page\" client:\"kind=url\"` }\n", "contradicts its field codec"},
		"form boolean":   {"//anvil:form\ntype Form struct { Agree bool `form:\"agree\" client:\"kind=text\"` }\n", "contradicts its field codec"},
		"enum query":     {enum + "//anvil:query\ntype Search struct { Mode Mode `query:\"mode\" client:\"kind=text\"` }\n", "contradicts its enum codec"},
		"enum property":  {enum + "//anvil:dto\ntype Input struct { Mode Mode `json:\"mode\" client:\"kind=text\"` }\n", ".Input.mode contradicts its field codec"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := fixture(t, "package sample\n"+test.source)
			if _, err := generateFixture(t.Context(), Options{Dir: dir}); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatal("codec contradiction was not a generation diagnostic", err)
			}
			if len(generatedSnapshot(t, dir)) != 0 {
				t.Fatal("invalid declaration published files")
			}
		})
	}
	// The same hints on matching plain strings still generate.
	dir := fixture(t, "package sample\n//anvil:query\ntype Search struct { Sites []string `query:\"site\" client:\"kind=url\"` }\n")
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
}
