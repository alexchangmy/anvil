package retirement

import (
	"strings"
	"testing"
)

func TestBareNameReportDoesNotNameAnOwnerTheDocumentNeverWrote(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"database/orm/rows": {{Name: "SyntheticPreflight", Replacement: "rows.PreflightRead"}},
	}
	checkDoc, _ := syntheticDocumentCheckers(t, entries, nil)
	err := checkDoc("guide.md", []byte("# Guide\n\nThe `SyntheticPreflight` span stands alone.\n"))
	want := "guide.md:3: [retired-api] `SyntheticPreflight` matches the retired `rows.SyntheticPreflight`; write the qualified name you mean (for example `pkg.SyntheticPreflight`), or use `rows.PreflightRead`."
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want %q, got %v", want, err)
	}
	if strings.Contains(err.Error(), "rows.SyntheticPreflight is retired") {
		t.Fatalf("bare name attributed to a package the document did not write: %v", err)
	}
	// A qualified spelling is the document's own claim and keeps the direct wording.
	err = checkDoc("guide.md", []byte("Use `rows.SyntheticPreflight` here.\n"))
	if err == nil || !strings.Contains(err.Error(), "rows.SyntheticPreflight is retired; use rows.PreflightRead.") {
		t.Fatalf("qualified spelling: %v", err)
	}
}

func TestBareNameReportListsEveryRetiredMember(t *testing.T) {
	rules := documentRules{replacements: map[string]string{
		"rows.OldCount":     "rows.Read(query).Count(ctx, executor)",
		"pkg.OldCount":      "",
		"orm.Page.OldCount": "orm.Page.Total",
		"rows.OldEach":      "rows.EachRead",
		"rows.Gone":         "",
	}}
	message := rules.retirementMessage("OldCount")
	want := "`OldCount` matches the retired `orm.Page.OldCount`, `pkg.OldCount`, `rows.OldCount`; write the qualified name you mean (for example `pkg.OldCount`), or use `orm.Page.Total` for `orm.Page.OldCount`, `rows.Read(query).Count(ctx, executor)` for `rows.OldCount`."
	if message != want {
		t.Fatalf("got  %q\nwant %q", message, want)
	}
	if got := rules.retirementMessage("Gone"); got != "`Gone` matches the retired `rows.Gone`; write the qualified name you mean (for example `pkg.Gone`)." {
		t.Fatalf("no replacement: %q", got)
	}
	if got := rules.retirementMessage("Unknown"); !strings.Contains(got, "no replacement is recorded") || strings.Contains(got, "matches the retired") {
		t.Fatalf("unmatched name: %q", got)
	}
}

func TestBareNameReportListsASharedReplacementOnce(t *testing.T) {
	rules := documentRules{replacements: map[string]string{
		"expr.OldNull": "database.JSONNull",
		"pkg.OldNull":  "database.JSONNull",
		"rows.OldNull": "rows.Null",
	}}
	want := "`OldNull` matches the retired `expr.OldNull`, `pkg.OldNull`, `rows.OldNull`; write the qualified name you mean (for example `pkg.OldNull`), or use `database.JSONNull` for `expr.OldNull`, `pkg.OldNull`, `rows.Null` for `rows.OldNull`."
	if got := rules.retirementMessage("OldNull"); got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestCommentDoesNotHideRetiredTextAfterIt(t *testing.T) {
	entries := map[string][]retiredDeclaration{
		"database/orm/rows": {{Name: "SyntheticCount", Replacement: "rows.Read(query).Count(ctx, executor)"}},
	}
	checkDoc, _ := syntheticDocumentCheckers(t, entries, nil)
	for name, text := range map[string]string{
		"after a comment":            "<!-- c --> rows.SyntheticCount(q)\n",
		"after a multi-line comment": "# T\n\n<!-- a\nb --> rows.SyntheticCount(q)\n",
		"before a comment":           "rows.SyntheticCount(q) <!-- c -->\n",
		"between comments":           "<!-- a --> rows.SyntheticCount(q) <!-- b -->\n",
		"after a comment block":      "<!-- c -->\n\n<!-- d --> rows.SyntheticCount(q)\n",
	} {
		t.Run(name, func(t *testing.T) {
			err := checkDoc("guide.md", []byte(text))
			if err == nil || !strings.Contains(err.Error(), "rows.SyntheticCount is retired") {
				t.Fatalf("retired text beside a comment was not checked: %v", err)
			}
		})
	}
	line := checkDoc("guide.md", []byte("<!-- a\nb --> rows.SyntheticCount(q)\n"))
	if line == nil || !strings.Contains(line.Error(), "guide.md:2:") {
		t.Fatalf("diagnostic line: %v", line)
	}
	for _, text := range []string{"<!-- rows.SyntheticCount(q) -->\n", "<!-- a\nrows.SyntheticCount(q)\nb -->\n", "<!-- a --> <!-- rows.SyntheticCount(q) -->\n"} {
		if err := checkDoc("guide.md", []byte(text)); err != nil {
			t.Errorf("comment contents are not teaching, got %v for %q", err, text)
		}
	}
}

func TestDocumentShapeRefusalsReachBothCheckers(t *testing.T) {
	for name, text := range map[string]string{
		"CR-only":  "# T\r\r```go\rrows.Read(q)\r```\r",
		"nesting":  strings.Repeat("> ", 17) + "x\n",
		"too long": strings.Repeat("a", 20000) + "\n",
	} {
		for label, check := range map[string]func(string, []byte) error{"framework": CheckDocument, "application": CheckApplicationDocument} {
			if err := check("AGENTS.md", []byte(text)); err == nil || !strings.Contains(err.Error(), "AGENTS.md:") {
				t.Errorf("%s/%s: shape violation not refused with a location: %v", label, name, err)
			}
		}
	}
}

func TestUnclosedCommentIsRefusedNotSkipped(t *testing.T) {
	err := CheckDocument("guide.md", []byte("# T\n\n<!-- abc\nrows.Read(q)\n"))
	if err == nil || !strings.Contains(err.Error(), `guide.md:3: [doc-comment] HTML comment: not closed; add "-->"`) {
		t.Fatalf("unclosed comment hid the rest of the document: %v", err)
	}
}
