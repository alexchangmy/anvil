package generate

import (
	"go/ast"
	"strings"
	"testing"
)

func TestDirectiveSpellingDiagnostic(t *testing.T) {
	t.Parallel()
	const correction = "invalid Anvil directive spelling; use //anvil:model"
	for _, tc := range []struct{ comment, want string }{
		{"//anvl:model table=x", correction},
		{"//anvil-model table=x", correction},
		{"//anvil :model table=x", correction},
		{"//anvl:model users", correction},
		{"//anvil-model users", correction},
		{"//anvil :model users", correction},
		{"// anvl:model", correction},
		{"// anvl:model table=x", correction},
		{"// anvil-model table=x", correction},
		{"// anvil :model table=x", correction},
		{"// anvil:model table=x", correction},
		{"//\tanvl:model table=x", correction},
		{"// anvl:model users", ""},
		{"// anvl:model table users", ""},
		{"// anvil-model users", ""},
		{"// anvil :model of an account", ""},
		{"// found: model of an account", ""},
		{"// boundary: model", ""},
		{"//anvil:unknown", "unsupported Anvil declaration directive"},
		{"//anvil:model users", "directive options require key=value"},
	} {
		t.Run(tc.comment, func(t *testing.T) {
			group := &ast.CommentGroup{List: []*ast.Comment{{Text: tc.comment}}}
			kind, _, err := directive(group)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.want {
				t.Fatalf("diagnostic = %q, want %q", got, tc.want)
			}
			if tc.want == "" && kind != "" {
				t.Fatalf("prose became a %s declaration", kind)
			}
			if got := mayDeclare([]byte(tc.comment)); got != (tc.want != "") {
				t.Fatalf("prefilter = %t, want %t", got, tc.want != "")
			}
		})
	}
}

func TestDirectivePrefilterAcceptsEveryParsedCommentForm(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"//anvil:dto":              true,
		"// anvil:dto":             true,
		"//\t anvil:enum":          true,
		"// anvil:dto":             true,
		"code // note\n// anvil:x": false,
		"x := \"anvil:dto\"":       false,
		"//\nanvil:dto":            false,
		"/* anvil:dto */":          false,
		"package sample":           false,
		"// Anvil owns this type":  false,
	} {
		if got := mayDeclare([]byte(text)); got != want {
			t.Errorf("mayDeclare(%q) = %t, want %t", text, got, want)
		}
	}
}

// Near misses must reach discovery so malformed declarations cannot disappear.
func TestSpacedDirectivesAreDiscovered(t *testing.T) {
	t.Parallel()
	dir := fixture(t, "package sample\n\n// anvil:enum\ntype Mode string\n\nconst Fast Mode = \"fast\"\n\n// anvil:dto\ntype Payload struct{ Mode Mode `json:\"mode\"` }\n")
	if _, err := generateFixture(t.Context(), Options{Dir: dir}); err == nil || !strings.Contains(err.Error(), "use //anvil:enum") {
		t.Fatalf("spaced directive was not rejected: %v", err)
	}
	if len(generatedSnapshot(t, dir)) != 0 {
		t.Fatal("invalid directive published output")
	}
	constrained := fixture(t, "package sample\n")
	write(t, constrained, "mode_platform.go", "//go:build anvil_never_selected\n\npackage sample\n\n// anvil:enum\ntype Mode string\n\nconst Fast Mode = \"fast\"\n")
	if _, err := generateFixture(t.Context(), Options{Dir: constrained}); err == nil || !strings.Contains(err.Error(), "build constraints") {
		t.Fatalf("constrained spaced directive was not reported: %v", err)
	}
}

func TestDirectiveProseIsNotDeclaration(t *testing.T) {
	t.Parallel()
	for _, comment := range []string{"// found: model of an account", "// anvil-model: comment", "// anvil: model of an account", "// anvl: model of an account", "// boundary: model", "// anvil_ui: model"} {
		if _, ok := directiveComment(comment); ok {
			t.Errorf("prose became a directive: %s", comment)
		}
	}
}
