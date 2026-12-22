package retirement

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var testDenied = map[string][]string{
	"kit":      {"OldFunc", "Box.OldMethod", "Config.OldField"},
	"kit/sub":  {"OldSub"},
	"gone/pkg": {PackageEntry},
}

func TestRetiredDataLayerAbsent(t *testing.T) {
	t.Parallel()
	if err := Check("../.."); err != nil {
		t.Fatal(err)
	}
}

func TestRetirementGuardRejectsReintroduction(t *testing.T) {
	imported := framework + "gone/pkg"
	cases := map[string]struct{ path, source string }{
		"directory":                   {"gone/pkg/", ""},
		"ordinary":                    {"sample/a.go", `package sample; import "` + imported + `"`},
		"test":                        {"sample/a_test.go", `package sample; import alias "` + imported + `"`},
		"ignored":                     {"sample/a.go", "//go:build ignore\n\npackage sample; import . \"" + imported + "\""},
		"compile fail":                {"testdata/compilefail/a.go", `package sample; import _ "` + imported + `"`},
		"nested cache":                {"sample/.cache/a.go", `package sample; import "` + imported + `"`},
		"escaped":                     {"sample/a.go", `package sample; import "` + strings.Replace(imported, "pkg", `\x70kg`, 1) + `"`},
		"tool":                        {"tools/a.go", `package sample; import "` + imported + `/sub"`},
		"nested module":               {"fixture/a.go", `package sample; import "` + imported + `"`},
		"filename":                    {"sample/other_legacy.go", `package sample`},
		"type":                        {"sample/a.go", `package sample; type LegacyType int`},
		"function":                    {"sample/a.go", `package sample; func LegacyCall(){}`},
		"field":                       {"sample/a.go", `package sample; type T struct { LegacyField int }`},
		"parameter":                   {"sample/a.go", `package sample; func f[LegacyParam any](){}`},
		"deprecated":                  {"sample/a.go", "package sample\n// Deprecated: old.\nfunc Call(){}"},
		"grouped":                     {"sample/a.go", "package sample\n/* Deprecated: old. */\ntype (Exported int)"},
		"spec":                        {"sample/a.go", "package sample\ntype (\n// Deprecated: old.\nExported int\n)"},
		"method":                      {"sample/a.go", "package sample\ntype T int\n// Deprecated: old.\nfunc (T) Call(){}"},
		"deprecated embedded field":   {"sample/a.go", "package sample\ntype Embedded struct{}\ntype Public struct {\n// Deprecated: old.\nEmbedded\n}"},
		"deprecated embedded pointer": {"sample/a.go", "package sample\ntype Embedded[T any] struct{}\ntype Public struct {\n// Deprecated: old.\n*Embedded[int]\n}"},
		"alias":                       {"sample/a.go", `package sample; import q "` + imported + `"; type A[T any] = q.Query[T]; type B[T any] = A[T]`},
		"bridge":                      {"kit/neutral.go", `package kit; func OldFunc(){}`},
		"dot bridge alias":            {"sample/a.go", `package sample; import . "` + framework + `kit/sub"; type Renamed = OldSub[int]`},
		"imported bridge alias":       {"sample/a.go", `package sample; import old "` + framework + `kit/sub"; type Renamed = old.OldSub[int]`},
		"bridge alias":                {"kit/sub/neutral.go", `package sub; type OldSub = int`},
		"parenthesized receiver":      {"kit/neutral.go", `package kit; type Box int; func (p (Box)) OldMethod(){}`},
		"forwarding method":           {"kit/neutral.go", `package kit; type Box int; func (Box) OldMethod(){}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
			if name == "nested module" {
				writeSource(t, root, "fixture/go.mod", "module fixture\n")
			}
			if strings.HasSuffix(tc.path, "/") {
				if err := os.MkdirAll(filepath.Join(root, tc.path), 0755); err != nil {
					t.Fatal(err)
				}
			} else {
				writeSource(t, root, tc.path, tc.source)
			}
			if err := checkWithDenied(root, testDenied); err == nil {
				t.Fatal("reintroduction accepted")
			}
		})
	}
}

func TestRetirementGuardAcceptsNativeAndHistoricalText(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "go.mod", "module example\n")
	writeSource(t, root, "testdata/archive/a.go.txt", `package old; type LegacyType int`)
	writeSource(t, root, ".cache/x/a.go", `package old; import "`+framework+`gone/pkg"`)
	writeSource(t, root, "native/a.go", `package native; const Historical = "LegacyName"; type Native int`)
	if err := checkWithDenied(root, testDenied); err != nil {
		t.Fatal(err)
	}
}

func TestRetirementGuardRequiresFrameworkPrefixForRetiredPackages(t *testing.T) {
	denied := map[string][]string{"context": {PackageEntry}}
	root := t.TempDir()
	writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
	writeSource(t, root, "sample/std.go", `package sample; import "context"; var _ context.Context`)
	if err := checkWithDenied(root, denied); err != nil {
		t.Fatalf("stdlib import rejected by retired framework package: %v", err)
	}
	writeSource(t, root, "sample/bad.go", `package sample; import "`+framework+`context"`)
	if err := checkWithDenied(root, denied); err == nil {
		t.Fatal("retired framework import accepted")
	}
}

func writeSource(t *testing.T, root, path, source string) {
	t.Helper()
	path = filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestRetirementDenialLedger(t *testing.T) {
	t.Parallel()
	run := func(t *testing.T, denied map[string][]string) {
		t.Helper()
		for owner, names := range denied {
			for _, name := range names {
				t.Run(owner+"/"+name, func(t *testing.T) {
					t.Parallel()
					root := t.TempDir()
					writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
					source := "package sample; "
					if name == PackageEntry {
						writeSource(t, root, "sample/a.go", `package sample; import _ "`+framework+owner+`"`)
					} else if receiver, method, ok := strings.Cut(name, "."); ok {
						source += "type " + receiver + " struct{}; func (" + receiver + ") " + method + "(){}"
					} else {
						source += "type " + name + " int"
					}
					if name != PackageEntry {
						writeSource(t, root, owner+"/neutral.go", source)
					}
					if err := checkWithDenied(root, denied); err == nil {
						t.Fatal("denial ledger entry not enforced")
					}
				})
			}
		}
	}
	denied, err := declarations()
	if err != nil {
		t.Fatal(err)
	}
	run(t, denied)
	run(t, testDenied)
}

func TestRetirementGuardRejectsDirectorySymlink(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
	if err := os.MkdirAll(filepath.Join(root, "gone"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "gone/pkg")); err != nil {
		t.Fatal(err)
	}
	if err := checkWithDenied(root, testDenied); err == nil {
		t.Fatal("retired package symlink accepted")
	}
}

func TestRetirementGuardPublicMethodSets(t *testing.T) {
	cases := []struct {
		name, declaration, implementation string
		denied                            bool
	}{
		{"generic alias", "type Box[T any] = renamed[T]", "type renamed[T any] int; func (renamed[T]) OldMethod() {}", true},
		{"pointer alias", "type Box[T any] = renamed[T]", "type renamed[T any] int; func (*renamed[T]) OldMethod() {}", true},
		{"alias chain", "type intermediate[T any] = renamed[T]; type Box[T any] = intermediate[T]", "type renamed[T any] int; func (*renamed[T]) OldMethod() {}", true},
		{"promoted value", "type Box[T any] struct { renamed[T] }", "type renamed[T any] int; func (renamed[T]) OldMethod() {}", true},
		{"promoted pointer", "type Box[T any] struct { renamed[T] }", "type renamed[T any] int; func (*renamed[T]) OldMethod() {}", true},
		{"embedded pointer", "type Box[T any] struct { *renamed[T] }", "type renamed[T any] int; func (*renamed[T]) OldMethod() {}", true},
		{"unrelated type", "type Box[T any] struct{}; type Unrelated[T any] = renamed[T]", "type renamed[T any] int; func (*renamed[T]) OldMethod() {}", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
			writeSource(t, root, "kit/types.go", "package kit; "+tc.implementation)
			// These declarations must be checked even when ordinary Go package
			// discovery would omit the file. The method lives in another file.
			writeSource(t, root, "kit/exposed.go", "//go:build ignore\n\npackage kit; "+tc.declaration)
			err := checkWithDenied(root, testDenied)
			if tc.denied {
				if err == nil || !strings.Contains(err.Error(), "retired public selector "+framework+"kit.Box.OldMethod") {
					t.Fatalf("expected exposed method denial, got %v", err)
				}
			} else if err != nil {
				t.Fatalf("unrelated method rejected: %v", err)
			}
		})
	}
}

func TestRetirementGuardExposures(t *testing.T) {
	cases := []struct {
		name, owner, source, want string
	}{
		{"deprecated embedding through alias", "sample", "type Embedded struct{}; type hidden struct {\n// Deprecated: removed embedding.\nEmbedded\n}; type Public = hidden", "deprecated exposed declaration"},
		{"variable method", "kit", "type hidden struct{}; func (hidden) OldMethod() {}; var Box = hidden{}", "retired public selector " + framework + "kit.Box.OldMethod"},
		{"variable pointer method", "kit", "type hidden struct{}; func (*hidden) OldMethod() {}; var Box hidden", "retired public selector " + framework + "kit.Box.OldMethod"},
		{"constant method", "kit", "type hidden int; func (hidden) OldMethod() {}; const Box hidden = 0", "retired public selector " + framework + "kit.Box.OldMethod"},
		{"variable interface method", "kit", "var Box interface { OldMethod() }", "retired public selector " + framework + "kit.Box.OldMethod"},
		{"alias field", "kit", "type hidden struct { OldField int }; type Config = hidden", "retired public selector " + framework + "kit.Config.OldField"},
		{"promoted field", "kit", "type hidden struct { OldField int }; type Config struct { hidden }", "retired public selector " + framework + "kit.Config.OldField"},
		{"pointer promoted field", "kit", "type hidden struct { OldField int }; type Config struct { *hidden }", "retired public selector " + framework + "kit.Config.OldField"},
		{"variable field", "kit", "var Config struct { OldField int }", "retired public selector " + framework + "kit.Config.OldField"},
		{"deprecated hidden type", "sample", "// Deprecated: hidden type.\ntype hidden struct{}; type Public = hidden", "deprecated exposed declaration"},
		{"deprecated hidden method", "sample", "type hidden struct{}\n// Deprecated: hidden method.\nfunc (hidden) Call() {}\nvar Public hidden", "deprecated exposed declaration"},
		{"deprecated promoted field", "sample", "type hidden struct {\n// Deprecated: hidden field.\nField int\n}; type Public struct { hidden }", "deprecated exposed declaration"},
		{"deprecated interface method", "sample", "type hidden interface {\n// Deprecated: hidden method.\nCall()\n}; var Public hidden", "deprecated exposed declaration"},
		{"deprecated interface embedding", "sample", "type other interface { Call() }; type hidden interface {\n// Deprecated: embedded contract.\nother\n}; type Public = hidden", "deprecated exposed declaration"},
		{"deprecated inline interface embedding", "sample", "type other interface { Call() }; var Public interface {\n// Deprecated: embedded contract.\nother\n}", "deprecated exposed declaration"},
		{"deprecated result", "sample", "type hidden struct {\n// Deprecated: hidden field.\nField int\n}; func Public() hidden { return hidden{} }", "deprecated exposed declaration"},
		{"deprecated variable", "sample", "// Deprecated: variable.\nvar Public int", "deprecated exposed declaration"},
		{"deprecated constant", "sample", "// Deprecated: constant.\nconst Public = 1", "deprecated exposed declaration"},
		{"deprecated function", "sample", "// Deprecated: function.\nfunc Public() {}", "deprecated exposed declaration"},
		{"unexposed declaration", "sample", "type hidden struct {\n// Deprecated: private API.\nField int\n}; type Public struct { private hidden }", ""},
		{"unrelated selector", "kit", "type Config struct{}; var Other struct { OldField int }", ""},
		{"shared type before denied variable", "kit", "type hidden struct{}; func (hidden) OldMethod() {}; var AFirst hidden; var Box hidden", "retired public selector " + framework + "kit.Box.OldMethod"},
		{"shared type before denied field", "kit", "type hidden struct { OldField int }; var AFirst hidden; var Config hidden", "retired public selector " + framework + "kit.Config.OldField"},
		{"ambiguous promotion", "kit", "type left struct { OldField int }; type right struct { OldField int }; type Config struct { left; right }", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
			writeSource(t, root, tc.owner+"/source.go", "package sample\n"+tc.source)
			err := checkWithDenied(root, testDenied)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestRetirementGuardModuleLocations(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "go.mod", "module example\n")
	writeSource(t, root, "kit/a.go", "package sample; type hidden struct { OldField int }; var AFirst hidden")
	writeSource(t, root, "kit/b.go", "package sample; var Config hidden")
	if err := checkWithDenied(root, testDenied); err != nil {
		t.Fatal(err)
	}
	writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
	if err := checkWithDenied(root, testDenied); err == nil || !strings.Contains(err.Error(), "retired public selector "+framework+"kit.Config.OldField") {
		t.Fatalf("changed root module was not checked: %v", err)
	}
	writeSource(t, root, "kit/go.mod", "module example/nested\n")
	if err := checkWithDenied(root, testDenied); err != nil {
		t.Fatalf("nested module did not replace the parent owner: %v", err)
	}
	writeSource(t, root, "kit/go.mod", "module "+framework+"kit\n")
	if err := checkWithDenied(root, testDenied); err == nil || !strings.Contains(err.Error(), "retired public selector "+framework+"kit.Config.OldField") {
		t.Fatalf("changed nested module was not checked: %v", err)
	}
}

func TestRetirementGuardImportedDeprecation(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "go.mod", "module example\n")
	writeSource(t, root, "helper/helper.go", "package helper\ntype Hidden struct {\n// Deprecated: removed field.\nField int\n}")
	writeSource(t, root, "api/api.go", "package api; import \"example/helper\"; type Public = helper.Hidden")
	if err := Check(root); err == nil || !strings.Contains(err.Error(), "example/api.Public.Field") {
		t.Fatalf("imported declaration was not checked at its exposure: %v", err)
	}
}

func TestRetirementGuardNestedInterfaceDeprecations(t *testing.T) {
	for name, source := range map[string]string{
		"nested":         "type leaf interface { Call() }; type hidden interface {\n// Deprecated: embedded contract.\nleaf\n}; type Public interface { hidden }",
		"generic origin": "type leaf[T any] interface { Call(T) }; type hidden[T any] interface {\n// Deprecated: embedded contract.\nleaf[T]\n}; type middle[T any] interface { hidden[T] }; type Public interface { middle[int] }",
		"generic alias":  "type leaf[T any] interface { Call(T) }; type hidden[T any] interface {\n// Deprecated: embedded contract.\nleaf[T]\n}; type alias[T any] = hidden[T]; type Public interface { alias[int] }",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "go.mod", "module example\n")
			writeSource(t, root, "sample.go", "package sample\n"+source)
			err := Check(root)
			if err == nil || !strings.Contains(err.Error(), "deprecated exposed declaration example.Public") {
				t.Fatalf("nested interface annotation was not checked: %v", err)
			}
		})
	}
}

func TestRetirementGuardBuildVariants(t *testing.T) {
	cases := []struct {
		name, owner, ordinary, variant, shared string
		denied                                 bool
	}{
		{"field", "kit", "type Config struct{}", "type Config struct { OldField int }", "", true},
		{"alias field", "kit", "type Config struct{}", "type Config = hidden; type hidden struct { OldField int }", "", true},
		{"cross-file alias chain", "kit", "type Config struct{}", "type Config = middle; type hidden struct { OldField int }", "type middle = hidden", true},
		{"method", "kit", "type Box[T any] struct{}", "type Box[T any] struct{}; func (*Box[T]) OldMethod() {}", "", true},
		{"alias method", "kit", "type Box[T any] struct{}", "type Box[T any] = hidden[T]; type hidden[T any] struct{}; func (*hidden[T]) OldMethod() {}", "", true},
		{"interface method", "kit", "type Box interface{}", "type Box interface { OldMethod() }", "", true},
		{"benign duplicates", "kit", "type Config struct { Timeout int }", "type Config struct { Timeout string }", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
			writeSource(t, root, tc.owner+"/a_default.go", "//go:build !custom\n\npackage sample\n"+tc.ordinary)
			writeSource(t, root, tc.owner+"/z_custom.go", "//go:build custom\n\npackage sample\n"+tc.variant)
			if tc.shared != "" {
				writeSource(t, root, tc.owner+"/shared.go", "package sample\n"+tc.shared)
			}
			err := checkWithDenied(root, testDenied)
			if tc.denied {
				if err == nil || !strings.Contains(err.Error(), "declaration independent of build selection") {
					t.Fatalf("variant declaration was not denied syntactically: %v", err)
				}
			} else if err != nil {
				t.Fatalf("legitimate mutually exclusive declarations rejected: %v", err)
			}
		})
	}
}

func TestRetirementGuardSharedViolationsAndCycles(t *testing.T) {
	t.Run("direct sharing deprecated field", func(t *testing.T) {
		root := t.TempDir()
		writeSource(t, root, "go.mod", "module example\n")
		writeSource(t, root, "sample.go", `package sample
type hidden struct {
	// Deprecated: old.
	Field int
}
var First hidden
var Second hidden
`)
		err := Check(root)
		if err == nil {
			t.Fatal("expected deprecation errors")
		}
		msg := err.Error()
		if !strings.Contains(msg, "example.First.Field") || !strings.Contains(msg, "example.Second.Field") {
			t.Fatalf("expected both First and Second to be reported, got: %v", err)
		}
	})

	t.Run("direct sharing deprecated method", func(t *testing.T) {
		root := t.TempDir()
		writeSource(t, root, "go.mod", "module example\n")
		writeSource(t, root, "sample.go", `package sample
type hidden struct{}
// Deprecated: old method.
func (hidden) Call() {}
var First hidden
var Second hidden
`)
		err := Check(root)
		if err == nil {
			t.Fatal("expected deprecation errors on method")
		}
		msg := err.Error()
		if !strings.Contains(msg, "example.First.Call") || !strings.Contains(msg, "example.Second.Call") {
			t.Fatalf("expected both First and Second Call methods to be reported, got: %v", err)
		}
	})

	t.Run("cycle reaching deprecated", func(t *testing.T) {
		root := t.TempDir()
		writeSource(t, root, "go.mod", "module example\n")
		writeSource(t, root, "sample.go", `package sample
type Node struct {
	Next *Node
	Leaf *hidden
}
type hidden struct {
	// Deprecated: old.
	Field int
}
var First Node
var Second Node
`)
		err := Check(root)
		if err == nil {
			t.Fatal("expected deprecation errors through cycle")
		}
		msg := err.Error()
		if !strings.Contains(msg, "example.First.Leaf.Field") || !strings.Contains(msg, "example.Second.Leaf.Field") {
			t.Fatalf("expected both First and Second to be reported through cycle, got: %v", err)
		}
	})

	t.Run("clean cycle does not report false positive", func(t *testing.T) {
		root := t.TempDir()
		writeSource(t, root, "go.mod", "module example\n")
		writeSource(t, root, "sample.go", `package sample
type Node struct {
	Next *Node
	Value int
}
var First Node
var Second Node
`)
		if err := Check(root); err != nil {
			t.Fatalf("unexpected error on clean cycle: %v", err)
		}
	})
}

// A compile-fail case is a wrong guess that must keep failing to compile, so
// naming a retired name there is allowed; the same text anywhere else is a use.
func TestRetiredNameInCompileFailCaseIsNotAUse(t *testing.T) {
	const use = `package invalid

import "` + framework + `kit"

var _ = kit.OldFunc
`
	for path, rejected := range map[string]bool{
		"testdata/compilefail/case/invalid.go":                  false,
		"tests/fixtures/x/testdata/compilefail/case/invalid.go": false,
		"sample/a.go":                      true,
		"sample/testdata/other/invalid.go": true,
	} {
		root := t.TempDir()
		writeSource(t, root, "go.mod", "module "+strings.TrimSuffix(framework, "/")+"\n")
		writeSource(t, root, "kit/kit.go", "package kit\n\nfunc Other() {}\n")
		writeSource(t, root, path, use)
		err := checkWithDenied(root, testDenied)
		if rejected && (err == nil || !strings.Contains(err.Error(), "reference to retired kit.OldFunc")) {
			t.Errorf("%s: use of a retired name accepted: %v", path, err)
		}
		if !rejected && err != nil {
			t.Errorf("%s: compile-fail case refused: %v", path, err)
		}
	}
}

func TestRetiredPackageImportComesFromTheLedger(t *testing.T) {
	denied := map[string][]string{"gone/pkg": {"Old", PackageEntry}, "kept": {"Old"}}
	for imported, want := range map[string]bool{"gone/pkg": true, "gone/pkg/sub": true, "gone/pkgx": false, "kept": false, "kept/sub": false} {
		if _, got := retiredPackage(denied, imported); got != want {
			t.Errorf("import %s: retired = %v, want %v", imported, got, want)
		}
	}
}
