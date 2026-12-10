package generate

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

const messageSource = `package sample
import "github.com/alexchangmy/anvil/decimal"
//anvil:message key=cart.items plural=count
type ItemsArgs struct {Name string ` + "`json:\"name\"`" + `;Count decimal.Decimal ` + "`json:\"count\"`" + `}
//anvil:message key=label
type Label struct{}
//anvil:enum labels=enum.status
type Status string
const(Ready Status="ready";PendingReview Status="pending")
//anvil:enum labels=projects.status trim_type=true
type ProjectStatus string
const(ProjectStatusDraft ProjectStatus="draft";ProjectStatusInReview ProjectStatus="review";ProjectStatus2FA ProjectStatus="2fa")
`

func TestMessageGenerationSharesDTOContractAndTypedArguments(t *testing.T) {
	dir := fixture(t, messageSource)
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	first := generatedSnapshot(t, dir)
	for _, symbol := range []string{"func ItemsArgsMessage()", "message.Message[ItemsArgs]", "func ItemsArgsJSON()", "func ItemsArgsValidationFields()"} {
		if !strings.Contains(first["items_args_anvil.gen.go"], symbol) {
			t.Fatal("missing generated message API", symbol)
		}
	}
	if !strings.Contains(first["status_anvil.gen.go"], `LabelKey: "enum.status.pending_review"`) {
		t.Fatal("enum label did not follow the actual case list")
	}
	// trim_type drops the type name from label keys; case names stay the Go names.
	for _, want := range []string{`Name: "ProjectStatusDraft", Value: ProjectStatusDraft, LabelKey: "projects.status.draft"`, `LabelKey: "projects.status.in_review"`} {
		if !strings.Contains(first["project_status_anvil.gen.go"], want) {
			t.Fatal("trimmed enum label", want)
		}
	}
	if report, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil || len(report.Written) != 0 || !reflect.DeepEqual(first, generatedSnapshot(t, dir)) {
		t.Fatal("message generation is not stable", err)
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "messages_runtime_test.go", `package sample_test
import("testing";"testing/fstest";sample "anvil.test/generator";"github.com/alexchangmy/anvil/i18n";"github.com/alexchangmy/anvil/i18n/message";"github.com/alexchangmy/anvil/decimal")
func TestGeneratedMessage(t *testing.T){
 locales,_:=i18n.NewLocaleSet("en","en")
 catalog,err:=message.Load(t.Context(),fstest.MapFS{"en/main.json":{Data:[]byte("{\"cart.items\":{\"$plural\":{\"one\":\"{{name}} has one\",\"other\":\"{{name}} has {{count}}\"}},\"label\":\"Label\"}")}},locales,i18n.CatalogOptions{},sample.ItemsArgsMessage().Registration(),sample.LabelMessage().Registration());if err!=nil{t.Fatal(err)}
 result,err:=sample.ItemsArgsMessage().Format(t.Context(),catalog,"en",sample.ItemsArgs{Name:"Ada",Count:decimal.FromInt64(2)});if err!=nil||result.Text!="Ada has 2"{t.Fatal(result,err)}
 key,err:=sample.PendingReview.EnumDescriptor().LabelKey(sample.PendingReview);if err!=nil||key!="enum.status.pending_review"{t.Fatal(key,err)}
 key,err=sample.ProjectStatusDraft.EnumDescriptor().LabelKey(sample.ProjectStatusDraft);if err!=nil||key!="projects.status.draft"{t.Fatal(key,err)}
}
`)
	command := exec.CommandContext(t.Context(), "go", "test", ".")
	command.Dir = dir
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated message failed: %v\n%s", err, output)
	}
	write(t, dir, "models.go", strings.Replace(messageSource, "key=cart.items", "key=cart.lines", 1))
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err == nil {
		t.Fatal("message key change did not invalidate output")
	}
	if !reflect.DeepEqual(first, generatedSnapshot(t, dir)) {
		t.Fatal("check changed output")
	}
}

func TestMessageGenerationRejectsInvalidParametersWithoutPublishing(t *testing.T) {
	fixtures := newRejectionFixtures(t)
	for name, source := range map[string]string{
		"missing key":       "//anvil:message\ntype Args struct{}",
		"bad key":           "//anvil:message key=Upper\ntype Args struct{}",
		"unknown option":    "//anvil:message key=label guessed=true\ntype Args struct{}",
		"plural absent":     "//anvil:message key=count plural=count\ntype Args struct{}",
		"plural text":       "//anvil:message key=count plural=count\ntype Args struct{Count string `json:\"count\"`}",
		"plural kind":       "//anvil:message key=count kind=ordinal\ntype Args struct{}",
		"float":             "//anvil:message key=count\ntype Args struct{Count float64}",
		"pointer":           "//anvil:message key=count\ntype Args struct{Count *int}",
		"optional":          "//anvil:message key=count\ntype Args struct{Count int `json:\"count,omitempty\"`}",
		"structured":        "//anvil:message key=count\ntype Args struct{Counts []int}",
		"bad parameter":     "//anvil:message key=count\ntype Args struct{Count int `json:\"bad.name\"`}",
		"duplicate key":     "//anvil:message key=label\ntype One struct{}\n//anvil:message key=label\ntype Two struct{}",
		"symbol collision":  "//anvil:message key=label\ntype Args struct{}\nfunc ArgsMessage(){}",
		"enum prefix":       "//anvil:enum labels=Upper\ntype State string\nconst Ready State=\"ready\"",
		"trim without type": "//anvil:enum labels=state trim_type=true\ntype State string\nconst(StateReady State=\"ready\";Pending State=\"pending\")",
		"trim inside word":  "//anvil:enum labels=state trim_type=true\ntype State string\nconst Statement State=\"statement\"",
		"trim to nothing":   "//anvil:enum labels=state trim_type=true\ntype State string\nconst State_ State=\"x\"",
		"trim value":        "//anvil:enum labels=state trim_type=yes\ntype State string\nconst StateReady State=\"ready\"",
		"trim no labels":    "//anvil:enum trim_type=true\ntype State string\nconst StateReady State=\"ready\"",
		"enum option":       "//anvil:enum labels=state guessed=true\ntype State string\nconst StateReady State=\"ready\"",
	} {
		t.Run(name, func(t *testing.T) {
			dir := fixtures.fixture(t, "package sample\n"+source+"\n")
			if _, err := generateFixture(t.Context(), Options{Dir: dir}); err == nil {
				t.Fatal("invalid message generated")
			}
			if len(generatedSnapshot(t, dir)) != 0 {
				t.Fatal("invalid message published output")
			}
		})
	}
}
