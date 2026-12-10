package retirement

import (
	"fmt"
	"strings"
	"testing"
)

func syntheticOwnerEntries() map[string][]retiredDeclaration {
	return map[string][]retiredDeclaration{
		"database/orm": {
			{Name: "Query.OldForUpdate", NoReplacement: true},
		},
		"database/orm/rows": {
			{Name: "SyntheticCount", Replacement: "rows.Read(query).Count(ctx, executor)"},
			{Name: "SyntheticPreflight", Replacement: "rows.PreflightRead"},
		},
		"database/orm/expr": {
			{Name: "SyntheticSelect", Replacement: "expr.AsSelected"},
		},
		"http": {
			{Name: "Endpoint.OldBodyValidation", Replacement: "http.JSONBody"},
			{Name: "Endpoint.OldMiddleware", Replacement: "http.WithMiddleware"},
			{Name: "Endpoint.OldScopes", Replacement: "http.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))"},
			{Name: "Endpoint.OldPermissions", Replacement: "http.Permissions"},
			{Name: "Endpoint.OldAuthorization", Replacement: "http.Authorize"},
			{Name: "AuthenticatedEndpoint.OldScopes", Replacement: "http.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))"},
			{Name: "AuthenticatedEndpoint.OldMiddleware", Replacement: "http.WithMiddleware"},
			{Name: "AuthenticatedEndpoint.OldPermissions", Replacement: "http.Permissions"},
			{Name: "AuthenticatedEndpoint.OldAuthorization", Replacement: "http.Authorize"},
			{Name: "AuthenticatedEndpoint.OldBodyValidation", Replacement: "http.JSONBody"},
		},
		"http/modelbinding": {
			{Name: "Endpoint.OldAuthorization", Replacement: "http.Authorize"},
		},
		"http/pagination": {
			{Name: "AuthenticatedNumberedEndpoint.OldScopes", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))"},
			{Name: "AuthenticatedNumberedEndpoint.OldPermissions", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Permissions(permissions)))"},
			{Name: "AuthenticatedNumberedEndpoint.OldAuthorization", Replacement: "pagination.AuthorizeActor"},
			{Name: "AuthenticatedSimpleEndpoint.OldScopes", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))"},
			{Name: "AuthenticatedSimpleEndpoint.OldPermissions", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Permissions(permissions)))"},
			{Name: "AuthenticatedSimpleEndpoint.OldAuthorization", Replacement: "pagination.AuthorizeActor"},
			{Name: "AuthenticatedCursorEndpoint.OldScopes", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))"},
			{Name: "AuthenticatedCursorEndpoint.OldPermissions", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Permissions(permissions)))"},
			{Name: "AuthenticatedCursorEndpoint.OldAuthorization", Replacement: "pagination.AuthorizeActor"},
			{Name: "authenticatedPageEndpoint.OldScopes", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))"},
			{Name: "authenticatedPageEndpoint.OldPermissions", Replacement: "pagination.Authenticated(endpoint, binding, http.AllOf(http.Permissions(permissions)))"},
			{Name: "authenticatedPageEndpoint.OldAuthorization", Replacement: "pagination.AuthorizeActor"},
		},
		"validation": {
			{Name: "Field.OldRules", Replacement: "validation.Rules"},
			{Name: "Rule.OldCheck", Replacement: "validation.Check"},
		},
	}
}

func syntheticOwnerRules(rules *documentRules) {
	if rules.CallArguments == nil {
		rules.CallArguments = map[string]int{}
	}
	rules.CallArguments["OldCheck"] = 3
	rules.CallArguments["OldForUpdate"] = 0
	rules.CallArguments["OldScopes"] = 1
	rules.CallArguments["OldAuthorization"] = 1
}

func TestPaginationDocumentationOwners(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	replacements := map[string]string{
		"OldScopes":        "pagination.Authenticated(endpoint, binding, http.AllOf(http.Scopes(scopes)))",
		"OldPermissions":   "pagination.Authenticated(endpoint, binding, http.AllOf(http.Permissions(permissions)))",
		"OldAuthorization": "pagination.AuthorizeActor",
	}
	for _, owner := range []string{"AuthenticatedNumberedEndpoint[P,F,A,T]", "AuthenticatedSimpleEndpoint[P,F,A,T]", "AuthenticatedCursorEndpoint[P,F,M,A,T]"} {
		ownerBase := strings.SplitN(owner, "[", 2)[0]
		for _, method := range []string{"OldScopes", "OldPermissions", "OldAuthorization"} {
			want := "pagination." + ownerBase + "." + method + " is retired; use " + replacements[method] + "."
			for _, imported := range []string{"github.com/alexchangmy/anvil/http/pagination", "example.test/pagination"} {
				code := fmt.Sprintf("package example\nimport pages %q\nfunc use(e pages.%s) { e.%s(option) }", imported, owner, method)
				err := checkDoc("AGENTS.md", []byte("```go\n"+code+"\n```\n"))
				if strings.HasPrefix(imported, "example.test/") {
					if err != nil {
						t.Fatal(err)
					}
				} else if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "ambiguous") {
					t.Fatalf("%s: want %q, got %v", code, want, err)
				}
			}
		}
	}
	for _, tc := range []struct{ code, want string }{
		{
			"e := pagination.Authenticated(page, binding)\ne.OldScopes(scopes)",
			"pagination.authenticatedPageEndpoint.OldScopes is retired; use " + replacements["OldScopes"] + ".",
		},
		{
			"package example\nimport p \"github.com/alexchangmy/anvil/http/pagination\"\nfunc use() { e := p.Authenticated(page, binding); e.OldAuthorization(policy) }",
			"pagination.authenticatedPageEndpoint.OldAuthorization is retired; use " + replacements["OldAuthorization"] + ".",
		},
	} {
		if err := checkDoc("AGENTS.md", []byte("```go\n"+tc.code+"\n```")); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: want %q, got %v", tc.code, tc.want, err)
		}
	}
	if err := checkDoc("AGENTS.md", []byte("```go\npagination.Authenticated(page, binding, http.AllOf(http.Scopes(scopes)))\npagination.AuthorizeActor(page, policy)\n```")); err != nil {
		t.Fatal(err)
	}
}

func TestTransactionRowLockOwners(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, pair := range [][2]string{
		{"TransactionScalarOf", "TransactionScalar[S,V]"},
		{"SelectTransactionCorrelatedScalar", "TransactionCorrelatedScalar[O,I,V]"},
		{"SelectTransactionCorrelatedRecord", "TransactionCorrelatedRecord[O,I,R]"},
		{"ProjectTransactionCorrelated", "TransactionCorrelatedRecord[O,I,R]"},
	} {
		for _, method := range []string{"OldForUpdate", "ForUpdate", "ForNoKeyUpdate", "ForShare", "ForKeyShare"} {
			for _, code := range []string{
				fmt.Sprintf("rows.%s.%s()", pair[1], method),
				fmt.Sprintf("rows.%s(selected).%s()", pair[0], method),
				fmt.Sprintf("q := rows.%s(selected)\nq.%s()", pair[0], method),
				fmt.Sprintf("var q rows.%s\nq.%s()", pair[1], method),
			} {
				if err := checkDoc("AGENTS.md", []byte("```go\n"+code+"\n```")); err != nil {
					t.Fatalf("%s: %v", code, err)
				}
			}
		}
	}
	if err := checkDoc("AGENTS.md", []byte("```go\norm.Query[User].OldForUpdate()\n```")); err == nil || !strings.Contains(err.Error(), "orm.Query.OldForUpdate is retired") {
		t.Fatal(err)
	}
}

func TestDocumentOwnerRetirements(t *testing.T) {
	checkDoc, checkApp := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, code := range []string{
		"http.Endpoint[P,Q,B,R].OldBodyValidation(rule)",
		"http.AuthenticatedEndpoint[P,Q,B,A,R].OldScopes(scopes)",
		"http.Endpoint.OldPermissions(permission)", "http.Endpoint.OldAuthorization(policy)",
		"http.Endpoint.OldMiddleware(middleware)",
		"modelbinding.Endpoint.OldAuthorization(policy)",
		"e := http.DefineEndpoint(route, query, body, response)\ne.OldBodyValidation(rule)",
		"e := anvilhttp.DefineEndpoint(route, query, body, response)\ne.OldMiddleware(middleware)",
		"e := http.Authenticated(endpoint, binding, rule)\ne.OldScopes(scope)",
		"validation.Field[Request,string].OldRules(rule)", "validation.Rule[string].OldCheck(ctx, input, limits)",
		"f := validation.DefineField[Request](\"name\", selectName)\nf.OldRules(rule)",
		"r := validation.Email[string]()\nr.OldCheck(ctx, input, limits)",
		"var r validation.Rule[string]\nr.OldCheck(ctx, input, limits)",
		"t := translations.Text{}\nt.Values().Entries()", "translations.Text.Values().Entries()",
		"orm.Query[User].OldForUpdate()", "table := orm.TableOf(b, &user.ID)\nq := table.Query()\nq.OldForUpdate()",
		"e := modelbinding.Bind(transport, resolver)\ne.OldAuthorization(policy)",
		"package example\nimport transport \"github.com/alexchangmy/anvil/http\"\nfunc example() { e := transport.DefineEndpoint(route, query, body, response); e.OldMiddleware(m) }",
	} {
		t.Run(code, func(t *testing.T) {
			for _, check := range []func(string, []byte) error{checkDoc, checkApp} {
				err := check(".claude/skills/api/SKILL.md", []byte("```go\n"+code+"\n```"))
				if err == nil || !strings.Contains(err.Error(), "retired") || strings.Contains(err.Error(), "ambiguous") {
					t.Fatalf("%s: %v", code, err)
				}
			}
		})
	}
}

func TestApplicationDocumentationFrameworkImports(t *testing.T) {
	checkDoc, checkApp := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, tc := range []struct {
		code             string
		frameworkRetired bool
	}{
		{"package example\nimport result \"github.com/alexchangmy/anvil/database/orm/rows\"\nfunc example() { result.SyntheticCount(items) }", false},
		{"package example\nimport expression \"github.com/alexchangmy/anvil/database/orm/expr\"\nfunc example() { expression.SyntheticSelect(mapping) }", false},
		{"package example\nimport . \"github.com/alexchangmy/anvil/database/orm/rows\"\nfunc example() { SyntheticPreflight(items) }", true},
	} {
		text := []byte("```go\n" + tc.code + "\n```")
		if err := checkApp("AGENTS.md", text); err == nil || !strings.Contains(err.Error(), " is retired;") {
			t.Fatalf("accepted imported retirement: %v", err)
		}
		if err := checkDoc("README.md", text); (err != nil) != tc.frameworkRetired {
			t.Fatalf("changed framework import detection for %s: %v", tc.code, err)
		}
	}
}

func TestApplicationDocumentationImportNames(t *testing.T) {
	_, checkApp := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, code := range []string{
		"package example\nimport result \"example.test/rows\"\nfunc example() { result.SyntheticCount(items) }",
		"package example\nimport result \"github.com/alexchangmy/anvil/database/orm/rows\"\nfunc example(result Custom) { result.SyntheticCount(items) }",
		"package example\nimport . \"github.com/alexchangmy/anvil/database/orm/rows\"\nfunc SyntheticCount(items []Item) {}\nfunc example() { SyntheticCount(items) }",
	} {
		if err := checkApp("AGENTS.md", []byte("```go\n"+code+"\n```")); err != nil {
			t.Fatalf("application name rejected: %v", err)
		}
	}
}

func TestApplicationDocumentationDotImportReferences(t *testing.T) {
	_, checkApp := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, tc := range []struct {
		name string
		code string
	}{
		{"function value", "var count = SyntheticCount"},
		{"local function value", "func example() { count := SyntheticCount; _ = count }"},
		{"argument", "func example() { register(SyntheticCount) }"},
		{"instantiated reference", "var count = SyntheticCount[Item]"},
		{"instantiated reference with multiple types", "var count = SyntheticCount[Item, Key]"},
		{"instantiated argument", "func example() { register(SyntheticCount[Item]) }"},
		{"outside shadowing block", "func example() { { SyntheticCount := custom; register(SyntheticCount) }; register(SyntheticCount) }"},
		{"before local declaration", "func example() { count := SyntheticCount; SyntheticCount := custom; register(SyntheticCount); _ = count }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := "package example\nimport . \"github.com/alexchangmy/anvil/database/orm/rows\"\n" + tc.code
			err := checkApp("AGENTS.md", []byte("```go\n"+code+"\n```"))
			if err == nil || !strings.Contains(err.Error(), "AGENTS.md:4: [retired-api] rows.SyntheticCount is retired; use rows.Read(query).Count(ctx, executor).") {
				t.Fatalf("accepted imported retirement or missing location: %v", err)
			}
			if strings.Count(err.Error(), "rows.SyntheticCount is retired; use rows.Read(query).Count(ctx, executor).") != 1 {
				t.Fatalf("expected one retired reference: %v", err)
			}
		})
	}
}

func TestApplicationDocumentationDotImportLocalNames(t *testing.T) {
	_, checkApp := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, tc := range []struct {
		name string
		code string
	}{
		{"package function", "var count = SyntheticCount\nfunc SyntheticCount() {}"},
		{"package variable", "var SyntheticCount = custom\nvar count = SyntheticCount"},
		{"local variable", "func example() { SyntheticCount := custom; count := SyntheticCount; register(SyntheticCount); _ = count }"},
		{"parameter", "func example(SyntheticCount func()) { register(SyntheticCount) }"},
		{"type parameter", "func example[SyntheticCount any]() { var count SyntheticCount; _ = count }"},
		{"local generic function", "var count = SyntheticCount[Item]\nfunc SyntheticCount[T any]() {}"},
		{"local generic argument", "func example() { register(SyntheticCount[Item]) }\nfunc SyntheticCount[T any]() {}"},
		{"method declaration", "type Report struct{}\nfunc (Report) SyntheticCount() {}"},
		{"field declaration", "type Report struct { SyntheticCount int }"},
		{"interface method", "type Report interface { SyntheticCount() }"},
		{"selector", "func example(report Report) { register(report.SyntheticCount) }"},
		{"field key", "var report = Report{SyntheticCount: 1}"},
		{"field key with local shadow", "var SyntheticCount = 1\nvar report = Report{SyntheticCount: 2}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := "package example\nimport . \"github.com/alexchangmy/anvil/database/orm/rows\"\n" + tc.code
			if err := checkApp("AGENTS.md", []byte("```go\n"+code+"\n```")); err != nil {
				t.Fatalf("application name rejected: %v", err)
			}
		})
	}
}

func TestDocumentRetainedOwners(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, code := range []string{
		"Scope.OldMiddleware", "http.Scope.OldMiddleware", "http.AssetMount.OldMiddleware",
		"Report.OldCheck", "ApplicationRule.OldCheck",
		"s := http.DefineScope(\"/api\", \"api\")\ns.OldMiddleware(m)",
		"http.DefineScope(\"/api\", \"api\").WithMiddleware(m).Within(parent).OldMiddleware(n)",
		"rows.ForUpdate(rows.Read(q))", "ForUpdate(rows.Read(q))", "orm.Lock(q)",
		"validation.Rules(field, rule)", "validation.Check(rule, ctx, input, limits)",
		"var text translations.Text\nvalues, loaded := text.Values()\n_ = loaded\nvalues.Entries()",
		"createTokenSession(config)", "authenticatedTransport(config)",
		"client.createTokenSession(config)", "client.authenticatedTransport(config)",
		"hasher, err := password.New(config)\n_ = err\nhasher.OldCheck(ctx, plain, stored)",
		"package example\nimport custom \"example.test/custom\"\nfunc example(r custom.Rule) { r.OldCheck(ctx) }",
		"fmt.Println(\"e.OldScopes(scope)\") // rule.OldCheck is just a comment",
	} {
		if err := checkDoc("AGENTS.md", []byte("```go\n"+code+"\n```")); err != nil {
			t.Fatalf("%s: %v", code, err)
		}
	}
}

func TestDocumentAmbiguousTeaching(t *testing.T) {
	checkDoc, checkApp := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, code := range []string{
		"endpoint.OldBodyValidation(rule)", "endpoint.OldMiddleware(m)", "endpoint.OldScopes(scopes)",
		"endpoint.OldPermissions(permissions)", "endpoint.OldAuthorization(policy)",
		"f.Field.OldRules(rule)", "rule.OldCheck(ctx, input, limits)", "text.Values().Entries()", "q.OldForUpdate()",
		"Values().Entries()", ".OldScopes(scope)",
		"http := unknown()\nhttp.Scope.OldMiddleware(m)",
		"s := http.DefineScope(\"/api\", \"api\")\ns = unknown()\ns.OldMiddleware(m)",
		"s := http.DefineScope(\"/api\", \"api\")\nif condition { s = unknown() }\ns.OldMiddleware(m)",
		"{ s := http.DefineScope(\"/api\", \"api\") }\ns.OldMiddleware(m)",
	} {
		for _, check := range []func(string, []byte) error{checkDoc, checkApp} {
			err := check("AGENTS.md", []byte("```go\n"+code+"\n```"))
			if err == nil || !strings.Contains(err.Error(), "ambiguous API teaching") || strings.Contains(err.Error(), " is retired;") {
				t.Fatalf("%s: %v", code, err)
			}
		}
	}
}

func TestDocumentAmbiguousCallShapes(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	for _, tc := range []struct {
		code string
		want string
	}{
		{"productionprofile.OldCheck()", ""},
		{"X.OldCheck()", ""},
		{"rule.OldCheck(ctx)", ""},
		{"rule.OldCheck(ctx, input)", ""},
		{"rule.OldCheck(ctx, input, limits)", "ambiguous API teaching"},
		{"(rule.OldCheck)(ctx, input, limits)", "ambiguous API teaching"},
		{"rule.OldCheck(ctx, input, limits, extra)", ""},
		{"rule.OldCheck(args...)", "ambiguous API teaching"},
		{"rule.OldCheck(ctx, args...)", "ambiguous API teaching"},
		{"rule.OldCheck(makeArgs())", "ambiguous API teaching"},
		{"rule.OldCheck((makeArgs()))", "ambiguous API teaching"},
		{"rule.OldCheck(makeArgs[string]())", "ambiguous API teaching"},
		{"package example\nfunc makeArgs() (int, int, int) { return 1, 2, 3 }\nfunc use(rule interface { OldCheck(int, int, int) }) { rule.OldCheck(makeArgs()) }", "ambiguous API teaching"},
		{"rule.OldCheck(makeArgs(), input)", ""},
		{"validation.Check(rule, ctx, input, limits)", ""},
		{"validation.Check(makeArgs())", ""},
		{"var rule validation.Rule[string]\nrule.OldCheck()", "validation.Rule.OldCheck is retired"},
		{"var rule validation.Rule[string]\nrule.OldCheck(makeArgs())", "validation.Rule.OldCheck is retired"},
		{"var rule validation.Rule[string]\nrule.OldCheck(args...)", "validation.Rule.OldCheck is retired"},
		{"rule.OldCheck", "ambiguous API teaching"},
		{"field.OldRules()", "ambiguous API teaching"},
		{"field.OldRules(rules...)", "ambiguous API teaching"},
		{"validation.Rules(field, rules...)", ""},
		{"settings.Validate()", ""},
		{"settings.Validate(ctx)", ""},
		{"q.OldForUpdate()", "ambiguous API teaching"},
		{"q.OldForUpdate(tx)", ""},
		{"q.OldForUpdate(args...)", "ambiguous API teaching"},
		{"rows.ForUpdate(rows.Read(q))", ""},
		{"endpoint.OldScopes(scopes)", "ambiguous API teaching"},
		{"endpoint.OldScopes()", ""},
		{"endpoint.OldScopes(first, second)", ""},
		{"endpoint.OldScopes(scopes...)", "ambiguous API teaching"},
		{"endpoint.OldAuthorization(policy)", "ambiguous API teaching"},
		{"endpoint.OldAuthorization()", ""},
		{"endpoint.OldAuthorization(first, second)", ""},
		{"endpoint.OldPermissions()", "ambiguous API teaching"},
		{"endpoint.OldPermissions(permissions...)", "ambiguous API teaching"},
		{"endpoint.OldBodyValidation(rules...)", "ambiguous API teaching"},
		{"endpoint.OldMiddleware(middleware...)", "ambiguous API teaching"},
		{"text.Values().Entries()", "ambiguous API teaching"},
		{"text.Values(input).Entries()", ""},
		{"text.Values().Entries(input)", ""},
		{"text.Values().Entries", "ambiguous API teaching"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			err := checkDoc("AGENTS.md", []byte("```go\n"+tc.code+"\n```"))
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}

func TestDocumentRegionsAndHistory(t *testing.T) {
	checkDoc, _ := syntheticDocumentCheckers(t, syntheticOwnerEntries(), syntheticOwnerRules)
	text := "<!-- app-owned:begin domain -->\nUse `http.Endpoint.OldBodyValidation`.\n<!-- app-owned:end domain -->"
	if err := checkDoc(".claude/skills/domain/references.md", []byte(text)); err == nil || !strings.Contains(err.Error(), "references.md:2:") {
		t.Fatal(err)
	}
	before := "<!-- orm-example: endpoint-before -->\n````go\nhttp.Endpoint.OldMiddleware(m)\n```\nhttp.Endpoint.OldScopes(scope)\n````\n"
	if err := checkDoc("docs/guides/orm-migration.md", []byte(before)); err == nil {
		t.Fatal("historical label exempted retired teaching")
	}
	if err := checkDoc("AGENTS.md", []byte(before)); err == nil {
		t.Fatal("app historical label exempted active teaching")
	}
	for _, text := range []string{"Use http.Endpoint.OldAuthorization.", "Use f.Field.OldRules.", "Use `translations.Text.Values().Entries()`.", "````go\nhttp.Endpoint.OldScopes(scope)\n````", "```text\nhttp.Endpoint.OldScopes(scope)\n```"} {
		if err := checkDoc("AGENTS.md", []byte(text)); err == nil {
			t.Fatalf("accepted %s", text)
		}
	}
}
