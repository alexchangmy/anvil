package retirement

import (
	"encoding/json"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func syntheticDocumentCheckers(t *testing.T, entries map[string][]retiredDeclaration, editRules func(*documentRules)) (checkDoc, checkApp func(string, []byte) error) {
	t.Helper()
	data, err := ledger.ReadFile("document_rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if editRules != nil {
		var rules documentRules
		if err := json.Unmarshal(data, &rules); err != nil {
			t.Fatal(err)
		}
		editRules(&rules)
		data, err = json.Marshal(rules)
		if err != nil {
			t.Fatal(err)
		}
	}
	strict, err := newDocumentCheckerWith(true, nil, entries, data)
	if err != nil {
		t.Fatal(err)
	}
	app, err := newDocumentCheckerWith(false, nil, entries, data)
	if err != nil {
		t.Fatal(err)
	}
	return strict.Check, app.Check
}

func isInternalImportPath(dir string) bool {
	return dir == "internal" || strings.HasPrefix(dir, "internal/") || strings.Contains(dir, "/internal/") || strings.HasSuffix(dir, "/internal")
}

func replacementBuildContexts() []build.Context {
	contexts := make([]build.Context, 0, len(surfaceConfigs))
	for _, cfg := range surfaceConfigs {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = cfg.goos, cfg.goarch, false
		contexts = append(contexts, ctx)
	}
	return contexts
}

func matchesSupportedBuild(contexts []build.Context, dir, name string) (bool, error) {
	for _, ctx := range contexts {
		ok, err := ctx.MatchFile(dir, name)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

func importableModulePackages(root string) (byPath map[string]string, byName map[string][]string, err error) {
	dirs, err := surfaceDirs(root)
	if err != nil {
		return nil, nil, err
	}
	contexts := replacementBuildContexts()
	byPath = make(map[string]string)
	byName = make(map[string][]string)
	for _, dir := range dirs {
		if isInternalImportPath(dir) {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(dir))
		files, err := os.ReadDir(full)
		if err != nil {
			return nil, nil, err
		}
		var pkgName string
		for _, entry := range files {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			ok, err := matchesSupportedBuild(contexts, full, entry.Name())
			if err != nil {
				return nil, nil, err
			}
			if !ok {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(full, entry.Name()), nil, parser.PackageClauseOnly)
			if err != nil {
				return nil, nil, err
			}
			pkgName = file.Name.Name
			break
		}
		if pkgName == "" || pkgName == "main" {
			continue
		}
		byPath[dir] = pkgName
		byName[pkgName] = append(byName[pkgName], dir)
	}
	return byPath, byName, nil
}

func resolveReplacementHeads(root string, entries map[string][]retiredDeclaration) ([]string, error) {
	byPath, byName, err := importableModulePackages(root)
	if err != nil {
		return nil, err
	}
	contexts := replacementBuildContexts()
	symbols := make(map[string]map[string]bool)
	loadSymbols := func(dir string) (map[string]bool, error) {
		if cached, ok := symbols[dir]; ok {
			return cached, nil
		}
		declared := make(map[string]bool)
		full := filepath.Join(root, filepath.FromSlash(dir))
		files, err := os.ReadDir(full)
		if err != nil {
			return nil, err
		}
		for _, entry := range files {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			ok, err := matchesSupportedBuild(contexts, full, entry.Name())
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(full, entry.Name()), nil, parser.SkipObjectResolution)
			if err != nil {
				return nil, err
			}
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil {
						declared[d.Name.Name] = true
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							declared[s.Name.Name] = true
						case *ast.ValueSpec:
							for _, name := range s.Names {
								declared[name.Name] = true
							}
						}
					}
				}
			}
		}
		symbols[dir] = declared
		return declared, nil
	}
	heads := regexp.MustCompile(`(?:^|[^A-Za-z0-9_.~+/-])([a-z][a-z0-9_~+-]*(?:/[a-z][a-z0-9_.~+-]*)*)\.([A-Z][A-Za-z0-9_]*)`)
	var issues []string
	for owner, members := range entries {
		seen := make(map[string]bool)
		for _, member := range members {
			if member.Name == "" || seen[member.Name] {
				issues = append(issues, "invalid or duplicate ledger entry "+owner+"."+member.Name)
				continue
			}
			seen[member.Name] = true
			for _, head := range heads.FindAllStringSubmatch(member.Replacement, -1) {
				qualifier, sym := head[1], head[2]
				var targetDir string
				if ownerPkg, ok := byPath[owner]; ok && ownerPkg == qualifier {
					// When the replacement names the ledger owner's own package, resolve
					// strictly to that import path, never another package sharing its name.
					targetDir = owner
				} else if _, ok := byPath[qualifier]; ok {
					// An exact import path (including top-level packages like "database"
					// or "http") resolves strictly to that package.
					targetDir = qualifier
				} else if strings.Contains(qualifier, "/") {
					issues = append(issues, owner+"."+member.Name+": replacement package "+qualifier+" is not importable")
					continue
				} else {
					dirs := byName[qualifier]
					if len(dirs) == 0 {
						issues = append(issues, owner+"."+member.Name+": unknown or non-importable replacement package "+qualifier)
						continue
					}
					if len(dirs) > 1 {
						issues = append(issues, owner+"."+member.Name+": ambiguous replacement package "+qualifier+" (matches "+strings.Join(dirs, ", ")+"); qualify by import path")
						continue
					}
					targetDir = dirs[0]
				}
				declared, err := loadSymbols(targetDir)
				if err != nil {
					return nil, err
				}
				if !declared[sym] {
					issues = append(issues, owner+"."+member.Name+": replacement "+qualifier+"."+sym+" does not exist in "+targetDir)
				}
			}
		}
	}
	return issues, nil
}

func TestReplacementHeadsResolve(t *testing.T) {
	entries, err := retiredDeclarations()
	if err != nil {
		t.Fatal(err)
	}
	issues, err := resolveReplacementHeads("../..", entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range issues {
		t.Error(issue)
	}
	// A replacement pointing at any importable module package resolves by import path
	// even when that package has no retirement entries of its own.
	synthetic := map[string][]retiredDeclaration{
		"database/orm": {
			{Name: "SyntheticOldExec", Replacement: "database.Executor"},
			{Name: "SyntheticOldSlot", Replacement: "extensions.BindSlot"},
			{Name: "SyntheticOldEndpoint", Replacement: "http.DefineEndpoint"},
			{Name: "SyntheticOldOptional", Replacement: "value.Optional"},
			{Name: "SyntheticOldCapture", Replacement: "webhook/capture.CapturedRequestDetail"},
		},
		"webhook/capture": {
			{Name: "SyntheticOldDetail", Replacement: "capture.CapturedRequestDetail"},
		},
	}
	issues, err = resolveReplacementHeads("../..", synthetic)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("real module replacements failed to resolve: %v", issues)
	}
	broken := map[string][]retiredDeclaration{
		"database/orm": {
			{Name: "UnknownPkg", Replacement: "nonexistentpkg.Thing"},
			{Name: "MissingSym", Replacement: "database.NoSuchExportedSymbol"},
			{Name: "InternalShort", Replacement: "safeerror.New"},
			{Name: "InternalPath", Replacement: "internal/safeerror.New"},
			{Name: "AmbiguousSameName", Replacement: "capture.CapturedRequestDetail"},
			{Name: "TypoPathPrefix", Replacement: "typo-webhook/capture.CapturedRequestDetail"},
		},
		"httpclient/capture": {
			// CapturedRequestDetail exists only in webhook/capture, not httpclient/capture.
			{Name: "WrongSameNameOwner", Replacement: "capture.CapturedRequestDetail"},
		},
	}
	issues, err = resolveReplacementHeads("../..", broken)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(issues, "\n")
	for _, want := range []string{
		"unknown or non-importable replacement package nonexistentpkg",
		"database.NoSuchExportedSymbol does not exist in database",
		"unknown or non-importable replacement package safeerror",
		"replacement package internal/safeerror is not importable",
		"ambiguous replacement package capture",
		"replacement package typo-webhook/capture is not importable",
		"capture.CapturedRequestDetail does not exist in httpclient/capture",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing expected error %q in:\n%s", want, joined)
		}
	}
	// Declarations in files excluded by build constraints (e.g. //go:build ignore)
	// are not importable and must not satisfy replacement resolution.
	tmpRoot := t.TempDir()
	writeSource(t, tmpRoot, "go.mod", "module example.test/mod\n")
	writeSource(t, tmpRoot, "kept/kept.go", "package kept\nfunc Real() {}\n")
	writeSource(t, tmpRoot, "kept/ignored.go", "//go:build ignore\n\npackage kept\nfunc Ignored() {}\n")
	tmpEntries := map[string][]retiredDeclaration{
		"kept": {
			{Name: "OldReal", Replacement: "kept.Real"},
			{Name: "OldIgnored", Replacement: "kept.Ignored"},
		},
	}
	issues, err = resolveReplacementHeads(tmpRoot, tmpEntries)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || !strings.Contains(issues[0], "kept.Ignored does not exist in kept") {
		t.Fatalf("expected only build-excluded symbol error, got: %v", issues)
	}
}

func TestRetirementReplacementDiagnostics(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"database/orm": {
			{Name: "SyntheticOldFilter", Replacement: "orm.Not(orm.Has(relation, predicates...))"},
			{Name: "SyntheticGone", NoReplacement: true},
			{Name: "SyntheticPredicate.OldNot", Replacement: "orm.Not(predicate)"},
		},
		"attachments": {
			{Name: "SyntheticAdd", Replacement: "attachments.AddFilesTo"},
		},
	}
	checkDoc, _ := syntheticDocumentCheckers(t, entries, nil)
	for _, test := range []struct{ code, want string }{
		{"orm.SyntheticOldFilter", "orm.SyntheticOldFilter is retired; use orm.Not(orm.Has(relation, predicates...))."},
		{"attachments.SyntheticAdd", "attachments.SyntheticAdd is retired; use attachments.AddFilesTo."},
		{"orm.SyntheticGone", "orm.SyntheticGone is retired; it has no replacement; remove this use and consult the current task guide."},
		{"orm.SyntheticPredicate.OldNot", "orm.SyntheticPredicate.OldNot is retired; use orm.Not(predicate)."},
	} {
		err := checkDoc("guide.md", []byte("# Guide\n\nUse `"+test.code+"`.\n"))
		if err == nil || !strings.Contains(err.Error(), "guide.md:3: [retired-api] "+test.want) {
			t.Fatalf("%s: %v", test.code, err)
		}
	}
}

func TestUnqualifiedRetirementKeepsCodeLine(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"database/orm": {{Name: "SyntheticOldFilter", Replacement: "orm.Not(predicate)"}},
	}
	checkDoc, _ := syntheticDocumentCheckers(t, entries, nil)
	err := checkDoc("guide.md", []byte("# Guide\n\n```go\nvar current = 1\n\nSyntheticOldFilter(relation)\n```\n"))
	if err == nil || !strings.Contains(err.Error(), "guide.md:6: [retired-api] `SyntheticOldFilter` matches the retired `orm.SyntheticOldFilter`; write the qualified name you mean") {
		t.Fatalf("retirement lost its source line: %v", err)
	}
}

func TestReplacementReportingRespectsExternalOwners(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"validation": {{Name: "Rule.OldCheck", Replacement: "validation.Check"}},
	}
	checkDoc, checkApp := syntheticDocumentCheckers(t, entries, nil)
	for _, check := range []func(string, []byte) error{checkDoc, checkApp} {
		for _, alias := range []string{"validation", "v"} {
			for _, owner := range []string{"example.test/validation", framework + "validation"} {
				code := "```go\npackage p\nimport " + alias + " \"" + owner + "\"\nvar check = " + alias + ".Rule.OldCheck\n```\n"
				err := check("AGENTS.md", []byte(code))
				if owner == "example.test/validation" {
					if err != nil {
						t.Fatalf("external owner rejected with alias %s: %v", alias, err)
					}
				} else if err == nil || !strings.Contains(err.Error(), "validation.Rule.OldCheck is retired;") {
					t.Fatalf("framework owner missed with alias %s: %v", alias, err)
				}
			}
		}
	}
}

func TestNestedPackageReplacementAliases(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"testkit/factory": {{Name: "SyntheticNew", Replacement: "factory.Define"}},
		"database/prune":  {{Name: "SyntheticModel", Replacement: "prune.ORMModel or prune.ORMSoftModel"}},
	}
	checkDoc, checkApp := syntheticDocumentCheckers(t, entries, nil)
	for _, test := range []struct{ owner, alias, member, replacement string }{
		{"testkit/factory", "f", "SyntheticNew", "factory.Define"},
		{"database/prune", "p", "SyntheticModel", "prune.ORMModel or prune.ORMSoftModel"},
	} {
		for _, alias := range []string{test.alias, path.Base(test.owner), "."} {
			expression := alias + "." + test.member
			if alias == "." {
				expression = test.member
			}
			code := "```go\npackage p\nimport " + alias + " \"" + framework + test.owner + "\"\nvar use = " + expression + "\n```\n"
			err := checkApp("AGENTS.md", []byte(code))
			if err == nil || !strings.Contains(err.Error(), "AGENTS.md:4: [retired-api] "+path.Base(test.owner)+"."+test.member+" is retired; use "+test.replacement+".") || strings.Contains(err.Error(), "no replacement") {
				t.Fatalf("lost replacement through %s: %v", alias, err)
			}
		}
		err := checkDoc("guide.md", []byte("Use `"+path.Base(test.owner)+"."+test.member+"`.\n"))
		if err == nil || !strings.Contains(err.Error(), "use "+test.replacement+".") {
			t.Fatalf("lost direct replacement: %v", err)
		}
	}
}

func TestQuotedGoImportsRetainOwnership(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"validation": {{Name: "Rule.OldCheck", Replacement: "validation.Check"}},
	}
	checkDoc, checkApp := syntheticDocumentCheckers(t, entries, nil)
	for _, check := range []func(string, []byte) error{checkDoc, checkApp} {
		for _, owner := range []string{"example.test/validation", "github.com/alexchangmy/anvil/validation"} {
			input := "> ```go\n> package p\n> import validation \"" + owner + "\"\n> var check = validation.Rule.OldCheck\n> ```\n"
			err := check("guide.md", []byte(input))
			if strings.HasPrefix(owner, "example.test") {
				if err != nil {
					t.Fatalf("external owner rejected: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "guide.md:4:") {
				t.Fatalf("framework owner escaped: %v", err)
			}
		}
	}
}
