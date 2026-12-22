package generate

import (
	"reflect"
	"strings"
	"testing"
)

func TestFreshFormGeneration(t *testing.T) {
	t.Parallel()
	source := strings.ReplaceAll(strings.ReplaceAll(querySource, "//anvil:query", "//anvil:form"), "query:\"", "form:\"")
	dir := fixture(t, source)
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	first := generatedSnapshot(t, dir)
	output := first["search_input_anvil.gen.go"]
	for _, want := range []string{"//\n// Example: SearchInputDescriptor()\nfunc SearchInputDescriptor()", "Query[SearchInput]", "SearchInputValidationFields()", "Field[SearchInput, MemberID]", "OptionalQueryParam[SearchInput, string]", "RepeatedQueryParam[SearchInput, State, States]"} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q: %s", want, output)
		}
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, generatedSnapshot(t, dir)) {
		t.Fatal("form output is not deterministic")
	}
	if _, err := generateFixture(t.Context(), Options{Dir: dir, Check: true}); err != nil {
		t.Fatal(err)
	}
}
func TestInvalidFormDeclarations(t *testing.T) {
	t.Parallel()
	fixtures := newRejectionFixtures(t)
	for name, source := range map[string]string{
		"pointer":     "//anvil:form\ntype Input struct{Name *string}",
		"nullable":    "import \"github.com/alexchangmy/anvil/value\"\n//anvil:form\ntype Input struct{Name value.Nullable[string]}",
		"duplicate":   "//anvil:form\ntype Input struct{A string `form:\"same\"`; B string `form:\"same\"`}",
		"collision":   "type InputValidationFieldSet struct{}\n//anvil:form\ntype Input struct{Name string}",
		"json-option": "//anvil:form\ntype Input struct{Name string `form:\",json\"`}",
	} {
		t.Run(name, func(t *testing.T) {
			dir := fixtures.fixture(t, "package sample\n"+source)
			if _, err := generateFixture(t.Context(), Options{Dir: dir}); err == nil {
				t.Fatal("invalid form accepted")
			}
			if len(generatedSnapshot(t, dir)) != 0 {
				t.Fatal("invalid form published output")
			}
		})
	}
}
