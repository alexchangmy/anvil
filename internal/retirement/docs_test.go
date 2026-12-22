package retirement

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func syntheticDocsEntries() map[string][]retiredDeclaration {
	return map[string][]retiredDeclaration{
		"database/orm": {
			{Name: "SyntheticFilter", Replacement: "orm.Not(predicate)"},
			{Name: "SyntheticMutate", Replacement: "a model Mutate<Field> method"},
			{Name: "SyntheticExtension", Replacement: "extensions.BindSlot"},
			{Name: "SyntheticOnly", Replacement: "orm.Ne"},
			{Name: "JSONContains", Replacement: "orm.ContainsDocument"},
			{Name: "Load", Replacement: "orm.LoadFrom"},
			{Name: "TimeBetween", Replacement: "orm.Between"},
		},
		"database/orm/rows": {
			{Name: "SyntheticPreflight", Replacement: "rows.PreflightRead"},
			{Name: "SyntheticScalar", Replacement: "rows.ReadScalar"},
			{Name: "SyntheticCount", Replacement: "rows.Read(query).Count(ctx, executor)"},
			{Name: "Query.SyntheticAll", Replacement: "rows.Read(query).All(ctx, executor)"},
			{Name: "Query.SyntheticOrderBy", Replacement: "rows.Read(query).OrderBy(...)"},
		},
		"database/orm/expr": {
			{Name: "SyntheticSelect", Replacement: "expr.AsSelected"},
		},
		"testkit/factory": {
			{Name: "SyntheticNew", Replacement: "factory.Define"},
		},
		"http": {
			{Name: "Endpoint.OldScopes", Replacement: "http.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))"},
			{Name: "Endpoint.OldBody", Replacement: "http.JSONBody"},
			{Name: "Endpoint.OldPermissions", Replacement: "http.Permissions"},
			{Name: "Endpoint.OldAuth", Replacement: "http.Authorize"},
		},
		"validation": {
			{Name: "Field.OldRules", Replacement: "validation.Rules"},
			{Name: "Rule.OldCheck", Replacement: "validation.Check"},
		},
	}
}

func syntheticDocsRules(rules *documentRules) {
	if rules.CallArguments == nil {
		rules.CallArguments = map[string]int{}
	}
	rules.CallArguments["OldCheck"] = 3
	rules.CallArguments["OldScopes"] = 1
	rules.CallArguments["OldAuth"] = 1
}

func TestApplicationDocumentationNames(t *testing.T) {
	checkDoc, checkApp := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	for _, text := range []string{
		"Codecs: `Text`, `DateTime`, `Decimal`, `Count`.",
		"Components: `Button`, `Input`, `Select`, `Dialog`, `Table`.",
		"Components: `<Select>`, `<Select value={value}>`, `</Select>`.",
		"```go\nCount(items)\nSelect(options)\nvar callback = Load\n```",
		"Use `Query[S, R].SyntheticAll` and `Query[S, R].SyntheticOrderBy`.",
		"Use `LegacyWidget` for the application's older widget.",
	} {
		if err := checkApp("AGENTS.md", []byte(text)); err != nil {
			t.Errorf("application names rejected in %q: %v", text, err)
		}
	}
	// Names a current package exports (Count, Load) are accepted bare;
	// retired names nothing exports are not.
	for _, text := range []string{
		"Helpers: `SyntheticPreflight`, `SyntheticScalar`, `SyntheticFilter`.",
		"Helpers: `SyntheticFilter`, `SyntheticPreflight`.",
		"```go\nSyntheticFilter(items)\nSyntheticScalar(options)\n```",
	} {
		if err := checkDoc("docs/guides/example.md", []byte(text)); err == nil {
			t.Errorf("framework accepted bare retired names in %q", text)
		}
	}
}

func TestFrameworkDocumentationPlaceholders(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	for _, tc := range []struct{ name, text string }{
		{"database/orm/README.md", "`SyntheticMutate<Field>(Input) (Stored, error)` and `Access<Field>() (Result, error)` use"},
		{"database/orm/README.md", "A nil constructor transform selects the matching `SyntheticMutate<Field>` method."},
		{"docs/guides/model-declarations.md", "Every Go-mutated field requires an `Input*` carrier. Startup rejects orphan/invalid `SyntheticMutate<Field>` and `Access<Field>` methods."},
		{"docs/guides/model-mutators.md", "A nil transform argument to `Input*Of` selects the matching `SyntheticMutate<Field>` method. Supply a typed `func(Input) (Stored, error)` instead when the transform is explicit."},
		{"docs/guides/model-mutators.md", "`SyntheticMutate<Field>` names a persisted Go field, independently of its SQL column tag."},
		{"README.md", "Use `SyntheticMutate<Field>` with `<Select>` and `<Select prop>` and `</Select>`."},
		{"README.md", "```\nSyntheticMutate<Field>(Input) (Stored, error)\nAccess<Field>() (Result, error)\nInput*Of\n```"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkDoc(tc.name, []byte(tc.text)); err != nil {
				t.Fatal(err)
			}
		})
	}
	if err := checkDoc("README.md", []byte("Use `SyntheticMutate<Field>` with `SyntheticMutate`.")); err == nil {
		t.Fatal("placeholder exempted a separate bare retired name")
	}
}

func TestDocumentationJavaScriptAndJSX(t *testing.T) {
	checkDoc, checkApp := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	for mode, check := range map[string]func(string, []byte) error{
		"framework":   checkDoc,
		"application": checkApp,
	} {
		t.Run(mode, func(t *testing.T) {
			for _, text := range []string{
				"Use `<Select>`, `<Select prop>`, `</Select>`, and `<Select />`.",
				"Use `<Select><Select prop /></Select>`.",
				"Use <Select> and <Select prop=\"rows.SyntheticCount\"> and </Select>.",
				"Use `<rows.SyntheticCount>` and `<Select prop={endpoint.OldScopes}>`.",
				"```\n<Select prop>\n</Select>\n```",
			} {
				if err := check("AGENTS.md", []byte(text)); err != nil {
					t.Errorf("JSX rejected in %q: %v", text, err)
				}
			}
			for _, language := range []string{"js", "javascript", "jsx", "ts", "typescript", "tsx", "TSX title=components"} {
				for _, marker := range []string{"```", "~~~~"} {
					text := marker + language + "\nrows.SyntheticCount(items)\nexpr.SyntheticSelect(options)\nendpoint.OldScopes(scopes)\nnullableJoinedText(joined)\n<Select />\n" + marker
					if err := check("AGENTS.md", []byte(text)); err != nil {
						t.Errorf("%s fence rejected: %v", language, err)
					}
					if err := check("AGENTS.md", []byte(text+"\nUse `rows.SyntheticCount(items)`.")); err == nil {
						t.Errorf("%s fence exempted following Go reference", language)
					}
				}
			}
			for _, text := range []string{
				"Use `<Select>` with `rows.SyntheticCount(items)`.",
				"Use `<Select>` with `validation.Rule[string].OldCheck(ctx, input, limits)`.",
				"```go\nif count < limit { rows.SyntheticCount(items) }\n```",
				"```go\nif value <count && rows.SyntheticCount(items) > 0 {}\n```",
			} {
				if err := check("AGENTS.md", []byte(text)); err == nil {
					t.Errorf("accepted retired Go reference in %q", text)
				}
			}
		})
	}
}

func TestDocumentationQualifiedRetirementLedger(t *testing.T) {
	check := func(t *testing.T, entries map[string][]retiredDeclaration, editRules func(*documentRules)) {
		t.Helper()
		checkDoc, checkApp := syntheticDocumentCheckers(t, entries, editRules)
		for owner, members := range entries {
			for _, member := range members {
				if member.Name == PackageEntry {
					t.Run(owner, func(t *testing.T) {
						t.Parallel()
						for _, fn := range []func(string, []byte) error{checkDoc, checkApp} {
							for _, text := range []string{
								"Import `" + owner + "`.",
								"Import `" + framework + owner + "`.",
								"```go\npackage p\nimport \"" + framework + owner + "\"\n```",
							} {
								if err := fn("AGENTS.md", []byte(text)); err == nil || !strings.Contains(err.Error(), "retired") {
									t.Errorf("accepted %q: %v", text, err)
								}
							}
						}
					})
					continue
				}
				spelling := path.Base(owner) + "." + member.Name
				t.Run(spelling, func(t *testing.T) {
					for _, fn := range []func(string, []byte) error{checkDoc, checkApp} {
						for _, text := range []string{"Use " + spelling + ".", "Use `" + spelling + "`.", "```go\n" + spelling + "()\n```"} {
							if err := fn("AGENTS.md", []byte(text)); err == nil || !strings.Contains(err.Error(), "retired") {
								t.Errorf("accepted %q: %v", text, err)
							}
						}
					}
				})
			}
		}
	}
	live, err := retiredDeclarations()
	if err != nil {
		t.Fatal(err)
	}
	check(t, live, nil)
	check(t, syntheticDocsEntries(), syntheticDocsRules)
}

func TestApplicationDocumentationRetiredTeaching(t *testing.T) {
	_, checkApp := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	for _, text := range []string{
		"Use `rows.Query[S, R].SyntheticAll` and `rows.Query[S, R].SyntheticOrderBy`.",
		"Use `translations.Text.Values().Entries()`.",
		"```go\nvalidation.DefineField[Request](\"name\", selectName).OldRules(rule)\n```",
	} {
		if err := checkApp("AGENTS.md", []byte(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
	// Live embedded rules check translations.Text.Values().Entries().
	if err := CheckApplicationDocument("AGENTS.md", []byte("Use `translations.Text.Values().Entries()`.")); err == nil {
		t.Error("embedded checker accepted retired chain")
	}
}

// A local variable, parameter or field may share its name with a package.
// Selecting a retired spelling from it is the application's own code.
func TestApplicationDocumentationOwnValuesNamedLikePackages(t *testing.T) {
	entries := syntheticDocsEntries()
	entries["gone/pkg"] = []retiredDeclaration{{Name: PackageEntry, Replacement: "kept/pkg"}}
	checkDoc, checkApp := syntheticDocumentCheckers(t, entries, syntheticDocsRules)
	const local = "```go\nrows := input.Rows\ntotal := rows.SyntheticCount\n```"
	for _, text := range []string{
		local,
		"```go\nfunc count(rows ReportRows) int { return rows.SyntheticCount }\n```",
		"```go\nvar rows ReportRows\nconsume(rows.SyntheticCount)\n```",
		"```go\nrows, err := load()\ntotal := rows.SyntheticCount\n```",
		"The handler reads `report.rows.SyntheticCount`.",
	} {
		if err := checkApp("AGENTS.md", []byte(text)); err != nil {
			t.Errorf("own value rejected in %q: %v", text, err)
		}
	}
	// A name the block does not declare still selects from the package, and an
	// import path is never the application's own value.
	for _, text := range []string{
		"Use `rows.SyntheticCount`.",
		"```go\ntotal := rows.SyntheticCount\n```",
		"```go\nexpr := input.Expr\ntotal := rows.SyntheticCount\n```",
		"```go\nrows := rows.SyntheticCount(items)\n```",
		"```go\nrows, err := rows.SyntheticCount(items)\n```",
		"```go\nrows := wrap(rows.SyntheticCount(items))\n```",
		"```go\nrows := input.Rows\nimport \"" + framework + "gone/pkg\"\n```",
		"Read the guide. gone/pkg.",
	} {
		if err := checkApp("AGENTS.md", []byte(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
	// Framework documents keep refusing every retired spelling.
	if err := checkDoc("AGENTS.md", []byte(local)); err == nil {
		t.Error("framework accepted a retired spelling")
	}
}

func TestApplicationDocumentationAmbiguousRetiredTeaching(t *testing.T) {
	_, checkApp := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	for _, tc := range []struct{ pattern, code string }{
		{".OldBody(", "endpoint.OldBody(rule)"},
		{".OldScopes(", "endpoint.OldScopes(scopes)"},
		{".OldPermissions(", "endpoint.OldPermissions(permissions)"},
		{".OldAuth(", "endpoint.OldAuth(policy)"},
		{"f.Field.OldRules", "f.Field.OldRules(rules...)"},
		{"rule.OldCheck(", "rule.OldCheck(ctx, input, limits)"},
		{"Values().Entries()", "text.Values().Entries()"},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			for _, text := range []string{"Use `" + tc.code + "`.", "```go\n" + tc.code + "\n```"} {
				err := checkApp(".claude/skills/api/SKILL.md", []byte(text))
				if err == nil || !strings.Contains(err.Error(), "ambiguous API teaching") {
					t.Fatalf("accepted ambiguous teaching %q: %v", text, err)
				}
			}
		})
	}
}

func TestDocumentationApplicationHelper(t *testing.T) {
	for _, check := range []func(string, []byte) error{CheckDocument, CheckApplicationDocument} {
		for _, text := range []string{
			"Use nullableJoinedText for joins.",
			"Use `nullableJoinedText` for joins.",
			"Use `nullableJoinedText(joined)` for joins.",
			"```go\nnullableJoinedText(joined)\n```",
		} {
			if err := check("AGENTS.md", []byte(text)); err != nil {
				t.Fatalf("application helper rejected: %v", err)
			}
		}
	}
}

func TestHistoricalLabelsCannotExemptRetiredTeaching(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	for _, name := range []string{"docs/guides/orm-migration.md", "docs/guides/validation.md", "AGENTS.md", ".claude/skills/model/SKILL.md"} {
		for _, body := range []string{"```go\nfield.OldRules(rules...)\n```", "Use `r.OldCheck`.", "| Former |\n| --- |\n| `field.OldRules(rules...)` |"} {
			if err := checkDoc(name, []byte("<!-- orm-example: example-before -->\n"+body)); err == nil {
				t.Fatalf("%s accepted retired teaching %q", name, body)
			}
		}
	}
}

func TestRetiredDocumentationBoundaries(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	before := "<!-- orm-example: query-before -->\n```go\norm.SyntheticFilter(predicate)\n```\n"
	if err := checkDoc("docs/guides/orm-migration.md", []byte(before)); err == nil {
		t.Fatal("historical label exempted retired teaching")
	}
	for _, tc := range []struct{ name, text string }{
		{"docs/guides/other.md", before},
		{"docs/guides/orm-migration.md", before + "orm.SyntheticFilter(predicate)"},
		{"docs/guides/orm-migration.md", "```go\norm.SyntheticFilter(predicate)\n```"},
		{"README.md", "Use orm.SyntheticExtension(slot,loader)."},
		{"README.md", "Use factory.SyntheticNew(build)."},
	} {
		if err := checkDoc(tc.name, []byte(tc.text)); err == nil {
			t.Errorf("accepted %s: %s", tc.name, tc.text)
		}
	}
}

func TestRetiredDocumentationUnqualifiedCode(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticDocsEntries(), syntheticDocsRules)
	for _, text := range []string{
		"Use `SyntheticFilter` and `SyntheticPreflight`.",
		"Use `Query[S, R].SyntheticOrderBy`.",
		"Use `Query[S, R].SyntheticAll`.",
		"Use `rows.Query[S, R].SyntheticAll`.",
		"```go\nvar saved = Query[S, R].SyntheticOrderBy\n```",
		"```go\nvar saved = Query[S, R].SyntheticAll\n```",
		"```\nSyntheticFilter(ctx, db, parents)\n```",
		"```\nQuery[S, R].SyntheticOrderBy\n```",
		"~~~\nQuery[S, R].SyntheticAll\n~~~",
		"Use `Query[S, map[K]R].SyntheticAll`.",
		"Use ``SyntheticPreflight(q)``.",
		"Use `SyntheticPreflight(ctx, q)`.",
		"Use `SyntheticScalar(ctx, db, q, yield)`.",
		"```go\nitems, err := SyntheticFilter(ctx, db, parents)\n```",
		"~~~go\nvar saved = SyntheticFilter\n~~~",
		"```go\nreturn SyntheticFilter\n```",
		"```go\nconsume(SyntheticFilter)\n```",
		"```go\nvar callback func() = SyntheticScalar\n```",
		"```go\nfunc build() { _ = SyntheticFilter(build) }\n```",
	} {
		if err := checkDoc("README.md", []byte(text)); err == nil {
			t.Errorf("accepted %s", text)
		}
	}
	if err := checkDoc("database/orm/rows/README.md", []byte("Use `Query.SyntheticOrderBy`.")); err == nil {
		t.Fatal("accepted local retired member")
	}
	for _, text := range []string{
		"Load resources. Each example is independent. Compile and SyntheticPreflight happen before execution.",
		"```go\ntype Message struct { Count int }\nx := Message{Count: 1}\n_ = x\nvalue := orm.Value[Model, V]{}\n_ = value\n```",
		"```go\nq.\nSelect(mapping)\n```",
		"Use `orm.Query[S].SyntheticOrderBy` and `orm.Query[S].SyntheticAll`.",
		"Use `orm.Compile(q)`, `rows.Read(q).Paginate(ctx, db, request)` and `orm.Query.SyntheticOrderBy`.",
		"```go\nfmt.Println(\"Load Each Compile\") // Load resources\nrows.EachRead(ctx, db, rows.Read(q), yield)\n```",
		// Declaring a function or method that shares a retired name is not a use of it.
		"```go\nfunc SyntheticPreflight(dependencies datatable.Dependencies) (*datatable.Manager, error) {\n\treturn datatable.New(dependencies, config)\n}\n```",
		"```go\nfunc (r Reports) SyntheticFilter(ctx context.Context) error { return nil }\n```",
		"```go\nfunc (r *Reports[T]) SyntheticScalar(yield func(T) bool) {}\n```",
	} {
		if err := checkDoc("README.md", []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	before := "<!-- orm-example: query-before -->\n```go\nSyntheticFilter(ctx, db, parents)\n```"
	if err := checkDoc("docs/guides/orm-migration.md", []byte(before)); err == nil {
		t.Fatal("historical label exempted retired teaching")
	}
	if err := checkDoc("README.md", []byte(before)); err == nil {
		t.Fatal("accepted before marker outside migration guide")
	}
}

func TestModelDirectiveAndRetiredDirectiveRule(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, nil, func(rules *documentRules) {
		rules.RetiredDirectives = []string{"olddirective"}
	})
	for _, name := range []string{"docs/guides/model-declarations.md", "database/AGENTS.md", "database/orm/README.md"} {
		if err := checkDoc(name, []byte("//anvil:model table=users var=Users key=ID")); err != nil {
			t.Fatal(err)
		}
		if err := checkDoc(name, []byte("//anvil:olddirective")); err == nil {
			t.Fatalf("%s accepted retired directive", name)
		}
	}
}

func TestDocumentationRetiredCommands(t *testing.T) {
	const command = "anvil sample oldcmd"
	const replacement = "use anvil sample newcmd"
	checkDoc, checkApp := syntheticDocumentCheckers(t, nil, func(rules *documentRules) {
		rules.RetiredCommands = map[string]string{command: replacement}
	})
	for _, spelling := range []string{command, strings.TrimPrefix(command, "anvil "), strings.ReplaceAll(command, " ", "\t")} {
		for _, text := range []string{"Run `" + spelling + " ./...`.", "```sh\n" + spelling + " ./...\n```", "Run " + spelling + "."} {
			for _, check := range []func(string, []byte) error{checkDoc, checkApp} {
				err := check("AGENTS.md", []byte(text))
				if err == nil || !strings.Contains(err.Error(), replacement) {
					t.Fatalf("missing retired command remedy: %v", err)
				}
			}
		}
	}
}

// One rule for every entry, decided from the recorded inventory: a bare retired
// name is refused in a framework document only when no current top-level export
// of any importable package has that name; a qualified retired name always is.
func TestBareRetiredNameFollowsTheInventory(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"database/orm": {
			{Name: "JSONContains", Replacement: "orm.ContainsDocument"},
			{Name: "JSONNull", Replacement: "database.JSONNull"},
			{Name: "Load", Replacement: "orm.LoadFrom"},
			{Name: "Count", Replacement: "orm.Count"},
			{Name: "Paginate", Replacement: "orm.Paginate"},
			{Name: "SyntheticOnly", Replacement: "orm.Ne"},
			{Name: "TimeBetween", Replacement: "orm.Between"},
		},
	}
	checkDoc, _ := syntheticDocumentCheckers(t, entries, nil)
	refused := func(text string) error {
		return checkDoc("guide.md", []byte("# Guide\n\n"+text+"\n"))
	}
	// Live namesakes: expr.JSONContains, database.JSONNull, i18n.Load, orm.Count, orm.Paginate.
	for _, live := range []string{"JSONContains", "JSONNull", "Load", "Count", "Paginate"} {
		if err := refused("The `" + live + "` helper takes a document."); err != nil {
			t.Errorf("bare %s has a current top-level export and was refused: %v", live, err)
		}
		if err := refused("```go\nvar current = " + live + "\n```"); err != nil {
			t.Errorf("bare %s in a code block has a current top-level export and was refused: %v", live, err)
		}
	}
	// No live namesake: refused, and the message lists the retired members it matches.
	err := refused("The `SyntheticOnly` filter.")
	if err == nil || !strings.Contains(err.Error(), "`SyntheticOnly` matches the retired `orm.SyntheticOnly`") {
		t.Fatalf("a bare retired name nothing exports must be refused with the honest message: %v", err)
	}
	// A method or field elsewhere with the same name is not a live namesake.
	if err := refused("The `TimeBetween` filter."); err == nil {
		t.Fatal("TimeBetween is only a method elsewhere; the bare name must stay refused")
	}
	// The qualified spelling of a retired entry is always refused, live namesake or not.
	for qualified, use := range map[string]string{"orm.JSONContains": "orm.ContainsDocument", "orm.Load": "orm.LoadFrom"} {
		err := refused("```go\nvar old = " + qualified + "\n```")
		if err == nil || !strings.Contains(err.Error(), qualified+" is retired") || use != "" && !strings.Contains(err.Error(), "use "+use) {
			t.Errorf("the retired %s must be refused: %v", qualified, err)
		}
	}
}

// The rule reads the inventory, so a name that left the live surface is refused
// bare as soon as the inventory is regenerated; no entry carries a flag.
func TestLiveNamesComeFromTopLevelExportsOnly(t *testing.T) {
	live, err := liveTopLevelNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"JSONNull", "JSONContains", "Load"} {
		if !live[name] {
			t.Errorf("%s should be a current top-level export", name)
		}
	}
	for _, name := range []string{"SyntheticOnly", "TimeBetween", "Anvil.Anything"} {
		if live[name] {
			t.Errorf("%s must not be a live top-level name", name)
		}
	}
}

func TestRetiredPackageImportPathInDocumentation(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"gone/pkg": {{Name: PackageEntry, Replacement: "kept/pkg"}},
		"oldtop":   {{Name: PackageEntry, Replacement: "kept"}},
	}
	checkDoc, checkApp := syntheticDocumentCheckers(t, entries, nil)
	for mode, check := range map[string]func(string, []byte) error{"framework": checkDoc, "application": checkApp} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct{ text, want string }{
				{"Import `gone/pkg` for queries.", "gone/pkg is retired; use kept/pkg."},
				{"Import `github.com/alexchangmy/anvil/gone/pkg`.", "gone/pkg is retired; use kept/pkg."},
				{"Import `gone/pkg/sub` for queries.", "gone/pkg is retired; use kept/pkg."},
				{"See [queries](gone/pkg/sub).", "gone/pkg is retired; use kept/pkg."},
				{"See [queries](../../gone/pkg/sub).", "gone/pkg is retired; use kept/pkg."},
				{"See [docs](https://pkg.go.dev/github.com/alexchangmy/anvil/gone/pkg).", "gone/pkg is retired; use kept/pkg."},
				{"Import `oldtop/sub` for subpackages.", "oldtop is retired; use kept."},
				{"See [sub](oldtop/sub).", "oldtop is retired; use kept."},
				{"```go\npackage example\nimport \"github.com/alexchangmy/anvil/gone/pkg\"\n```", "gone/pkg is retired; use kept/pkg."},
				{"```go\npackage example\nimport \"github.com/alexchangmy/anvil/gone/pkg/sub\"\n```", "gone/pkg is retired; use kept/pkg."},
			} {
				err := check("docs/guides/example.md", []byte(tc.text))
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("accepted retired package reference %q (want %q): %v", tc.text, tc.want, err)
				}
			}
			for _, allowed := range []string{
				"Use `pkg.package` as a field name.",
				"The package is oldtop now.",
				"Import `gone/pkg.v2` for v2 queries.",
				"Import `github.com/alexchangmy/anvil/gone/pkg.v2`.",
				"Import `gone/pkg+tools` for extra tools.",
				"Import `gone/pkg~1` for tilde packages.",
				"Import `gone/pkgother` for other queries.",
				"Import `xgone/pkg` for unrelated queries.",
				"Import `xoldtop/sub` for unrelated subpackages.",
				"See [tools](gone/pkg+tools).",
				"```go\npackage example\nimport \"example.test/gone/pkg\"\n```",
				"```go\npackage example\nimport \"example.test/oldtop/sub\"\n```",
				"```go\npackage example\nimport \"github.com/alexchangmy/anvil/gone/pkg.v2\"\n```",
			} {
				if err := check("docs/guides/example.md", []byte(allowed)); err != nil {
					t.Errorf("rejected allowed text %q: %v", allowed, err)
				}
			}
			// A Markdown link whose destination resolves to an existing regular file
			// inside the repository is a file link (owned by the link checker), not a Go import path.
			repo := t.TempDir()
			if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.test/app\n"), 0644); err != nil {
				t.Fatal(err)
			}
			notes := filepath.Join(repo, "docs", "gone", "pkg", "notes.md")
			if err := os.MkdirAll(filepath.Dir(notes), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(notes, []byte("# Notes\n"), 0644); err != nil {
				t.Fatal(err)
			}
			guide := filepath.Join(repo, "docs", "guide.md")
			if err := check(guide, []byte("Read [notes](gone/pkg/notes.md).\n")); err != nil {
				t.Errorf("rejected real repository file link: %v", err)
			}
		})
	}
}
