package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/internal/frameworkinfo"
)

// fakeGoScript is the one executable behind every fake go binary of this
// package. Executing a newly written file can be slow, so tests link to it.
var fakeGoScript string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "anvil-fake-go-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fakeGoScript = filepath.Join(dir, "go")
	if err := os.WriteFile(fakeGoScript, []byte("#!/bin/sh\n. \"${0%/*}/behaviour\"\n"), 0755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}

// fakeGo returns a go binary that runs body as a shell script.
func fakeGo(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "behaviour"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "go")
	if err := os.Symlink(fakeGoScript, binary); err != nil {
		t.Fatal(err)
	}
	return binary
}

func putDocumentation(t *testing.T, root, name, text string) {
	t.Helper()
	file := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
}

func documentationFixture(t *testing.T, mode string) (app, framework, goBinary string, build frameworkinfo.Build) {
	t.Helper()
	app, framework = t.TempDir(), t.TempDir()
	putDocumentation(t, app, "go.mod", "module example.test/app\nrequire "+frameworkinfo.ModulePath+" v0.1.1\n")
	putDocumentation(t, framework, "go.mod", "module "+frameworkinfo.ModulePath+"\n")
	putDocumentation(t, framework, "docs/guides/orm.md", "<a id=\"agent-entry\"></a>\n# Models\n")
	putDocumentation(t, app, "AGENTS.md", "Anvil guides: `orm#agent-entry`\n")
	metadata := struct {
		Path, Version, Dir string
		Main               bool
		Replace            *struct{ Path, Version string } `json:",omitempty"`
	}{Path: frameworkinfo.ModulePath, Version: "v0.1.1", Dir: framework}
	build = frameworkinfo.Build{Version: "v0.1.1"}
	switch mode {
	case "mismatch":
		build.Version = "v0.1.2"
	case "unversioned-tool":
		build.Version = ""
	case "unversioned-selection":
		metadata.Version = ""
	case "main":
		metadata.Main = true
	case "local":
		metadata.Replace = &struct{ Path, Version string }{}
	case "versioned-replacement":
		metadata.Version = "v0.1.0"
		metadata.Replace = &struct{ Path, Version string }{Path: frameworkinfo.ModulePath, Version: "v0.1.1"}
	case "cross-module", "different-replacements", "matching-replacement":
		metadata.Replace = &struct{ Path, Version string }{Path: "example.test/fork", Version: "v0.1.1"}
		if mode == "different-replacements" {
			build.Path = "example.test/other-fork"
		}
		if mode == "matching-replacement" {
			build.Path = "example.test/fork"
		}
	case "missing-cache":
		metadata.Dir = ""
	}
	data, err := json.Marshal(metadata)
	if err != nil {
		t.Fatal(err)
	}
	// Use the existing doctor executable seam. The child fails if selection could
	// download, mutate go.mod, consult a workspace or execute anything but metadata.
	script := `test "$GOWORK" = off && test "$GOPROXY" = off && test "$GOSUMDB" = off &&
test "$GOTOOLCHAIN" = local && test "$GOFLAGS" = -mod=readonly &&
test "$GOENV" = off && test "$GOVCS" = '*:off' || exit 91
if test "$1 $2" = 'list -find'; then cat "$ANVIL_TEST_GO_LIST" || exit 93; exit 0; fi
test "$1 $2 $3 $4" = 'list -m -json github.com/alexchangmy/anvil' || exit 92
printf '%s\n' ` + "'" + strings.ReplaceAll(string(data), "'", "'\"'\"'") + "'\n"
	goBinary = fakeGo(t, script)
	return
}

func documentationSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		value := fmt.Sprintf("%v %d", info.Mode(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			value += fmt.Sprintf(" %x", sha256.Sum256(data))
		} else if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(name)
			if err != nil {
				return err
			}
			value += target
		}
		snapshot[rel] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestDocsSelectedVersionAndOfflinePolicy(t *testing.T) {
	for _, mode := range []string{"match", "versioned-replacement", "cross-module", "different-replacements", "matching-replacement", "mismatch", "unversioned-tool", "unversioned-selection", "main", "local", "missing-cache"} {
		t.Run(mode, func(t *testing.T) {
			app, framework, goBinary, build := documentationFixture(t, mode)
			beforeApp, beforeFramework := documentationSnapshot(t, app), documentationSnapshot(t, framework)
			err := checkDocs(t.Context(), app, goBinary, build)
			want := ""
			switch mode {
			case "mismatch", "cross-module", "different-replacements":
				want = "module-pinned"
			case "unversioned-tool", "unversioned-selection", "main", "local":
				want = "unverifiable"
			case "missing-cache":
				want = "go mod download"
			}
			if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(beforeApp, documentationSnapshot(t, app)) || !reflect.DeepEqual(beforeFramework, documentationSnapshot(t, framework)) {
				t.Fatal("documentation check mutated app or selected module")
			}
		})
	}
}

func TestDocsActiveModuleInstructions(t *testing.T) {
	app, framework, goBinary, build := documentationFixture(t, "match")
	bad := "Anvil guides: `missing#anchor`\nUse `translations.Text.Values().Entries()`.\n"
	for _, dir := range []string{"node_modules", "vendor", "build", "dist", "target", ".cache", ".git", ".agents/skills", "testdata", "history/2026-11-05", ".claude/skills/workflow/history/20261105"} {
		putDocumentation(t, app, dir+"/AGENTS.md", bad)
		putDocumentation(t, app, dir+"/references.md", bad)
	}
	putDocumentation(t, app, ".claude/skills/workflow/notes-2026-11-05.md", bad)
	putDocumentation(t, app, "other-module/go.mod", "module example.test/other\n")
	putDocumentation(t, app, "other-module/AGENTS.md", bad)
	putDocumentation(t, app, "README.md", bad)
	putDocumentation(t, app, "web/AGENTS.md", "Anvil guides: `orm`\n")
	putDocumentation(t, app, ".claude/skills/workflow/references/recipe.md", "<!-- app-owned:begin policy -->\nAnvil guides: `orm#agent-entry`\n<!-- app-owned:end policy -->\n")
	if err := checkDocs(t.Context(), filepath.Join(app, "web"), goBinary, build); err != nil {
		t.Fatal(err)
	}
	// Check nested app-owned reference files as well as SKILL.md itself.
	putDocumentation(t, app, ".claude/skills/workflow/references/recipe.md", "<!-- app-owned:begin policy -->\n"+bad+"<!-- app-owned:end policy -->\n")
	beforeApp, beforeFramework := documentationSnapshot(t, app), documentationSnapshot(t, framework)
	err := checkDocs(t.Context(), app, goBinary, build)
	if err == nil {
		t.Fatal("accepted app-owned stale teaching")
	}
	for _, want := range []string{
		".claude/skills/workflow/references/recipe.md:2: [guide-missing] guide missing: missing or not a regular file in the selected framework",
		".claude/skills/workflow/references/recipe.md:3: [retired-api] cannot chain .Entries() onto translations.Text.Values(); unpack translations.Text.Values() before calling Entries().",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("missing %s: %v", want, err)
		}
	}
	if !reflect.DeepEqual(beforeApp, documentationSnapshot(t, app)) || !reflect.DeepEqual(beforeFramework, documentationSnapshot(t, framework)) {
		t.Fatal("failed check mutated files")
	}
}

func TestDocsChecksSkillsNamedLikeBuildDirectories(t *testing.T) {
	for _, skill := range []string{"build", "dist", "target", "coverage", "bin", "testdata"} {
		t.Run(skill, func(t *testing.T) {
			app, _, goBinary, build := documentationFixture(t, "match")
			putDocumentation(t, app, ".claude/skills/"+skill+"/SKILL.md", "Anvil guides: `missing`\n")
			err := checkDocs(t.Context(), app, goBinary, build)
			if err == nil || !strings.Contains(err.Error(), ".claude/skills/"+skill+"/SKILL.md") {
				t.Fatalf("skill was not checked: %v", err)
			}
		})
	}
}

func TestDocsRejectsWrongSelectedGuideAndToolBeforeScanning(t *testing.T) {
	app, framework, goBinary, build := documentationFixture(t, "match")
	putDocumentation(t, app, "docs/guides/orm.md", "<a id=\"only-in-app\"></a>\n")
	putDocumentation(t, app, "AGENTS.md", "Anvil guides: `orm#only-in-app`\n")
	if err := checkDocs(t.Context(), app, goBinary, build); err == nil || !strings.Contains(err.Error(), `[anchor-missing] anchor "only-in-app" of guide orm: not declared`) {
		t.Fatal(err)
	}
	putDocumentation(t, framework, "docs/guides/orm.md", "# Old pin without anchors\n")
	putDocumentation(t, app, "AGENTS.md", "Anvil guides: `orm#agent-entry`\n")
	if err := checkDocs(t.Context(), app, goBinary, build); err == nil || !strings.Contains(err.Error(), `[anchor-missing] anchor "agent-entry" of guide orm: not declared`) {
		t.Fatal(err)
	}
	build.Version = "v0.1.2"
	if err := checkDocs(t.Context(), app, goBinary, build); err == nil || !strings.Contains(err.Error(), "v0.1.2") || strings.Contains(err.Error(), "anchor-missing") {
		t.Fatal(err)
	}
}

func TestDocsSkillsMirrorIsNotFollowed(t *testing.T) {
	app, _, goBinary, build := documentationFixture(t, "match")
	putDocumentation(t, app, ".claude/skills/workflow/SKILL.md", "Anvil guides: `orm`\n")
	if err := os.Mkdir(filepath.Join(app, ".agents"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../.claude/skills", filepath.Join(app, ".agents/skills")); err != nil {
		t.Fatal(err)
	}
	if err := checkDocs(t.Context(), app, goBinary, build); err != nil {
		t.Fatal(err)
	}
}

func TestDocsSymlinkedApplicationRoot(t *testing.T) {
	app, _, goBinary, build := documentationFixture(t, "match")
	link := filepath.Join(t.TempDir(), "app-link")
	if err := os.Symlink(app, link); err != nil {
		t.Fatal(err)
	}
	if err := checkDocs(t.Context(), link, goBinary, build); err != nil {
		t.Fatal(err)
	}
	putDocumentation(t, app, "AGENTS.md", "Anvil guides: `missing`\n")
	if err := checkDocs(t.Context(), link, goBinary, build); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("symlinked root bypassed instructions: %v", err)
	}
}

func TestDocsBoundGoFenceAliasedImport(t *testing.T) {
	app, _, goBinary, build := documentationFixture(t, "match")
	source := "package example\nimport tr \"github.com/alexchangmy/anvil/translations\"\nfunc use(text tr.Text) { _ = text.Values().Entries() }\n"
	putDocumentation(t, app, "internal/content/use.go", source)
	listGoFiles(t, app, "internal/content/use.go")
	putDocumentation(t, app, ".claude/skills/content/SKILL.md", "<!-- compiled-source: internal/content/use.go -->\n```go\n"+source+"```\n")
	want := ".claude/skills/content/SKILL.md:5: [retired-api] cannot chain .Entries() onto translations.Text.Values(); unpack translations.Text.Values() before calling Entries()."
	if err := checkDocs(t.Context(), app, goBinary, build); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want %q, got %v", want, err)
	}
	source = "package example\nimport tr \"github.com/alexchangmy/anvil/translations\"\nfunc use(text tr.Text) { values, ok := text.Values(); _ = ok; _ = values.Entries() }\n"
	putDocumentation(t, app, "internal/content/use.go", source)
	putDocumentation(t, app, ".claude/skills/content/SKILL.md", "<!-- compiled-source: internal/content/use.go -->\n```go\n"+source+"```\n")
	if err := checkDocs(t.Context(), app, goBinary, build); err != nil {
		t.Fatal(err)
	}
}

func TestDocsApplicationNames(t *testing.T) {
	app, _, goBinary, build := documentationFixture(t, "match")
	putDocumentation(t, app, ".claude/skills/datatables/SKILL.md", "Codecs: `Text`, `DateTime`, `Decimal`, `Count`.\n")
	const tsx = "translations.Text.Values().Entries()\n"
	putDocumentation(t, app, "web/shared/rows.tsx", tsx)
	putDocumentation(t, app, "web/shared/AGENTS.md", "Components: `Button`, `Input`, `Select`, `<Select>`, `<Select prop>`, `</Select>`.\n<!-- compiled-source: web/shared/rows.tsx -->\n```tsx\n"+tsx+"```\n")
	if err := checkDocs(t.Context(), app, goBinary, build); err != nil {
		t.Fatal(err)
	}
	putDocumentation(t, app, ".claude/skills/datatables/SKILL.md", "Use `translations.Text.Values().Entries()`.\n")
	if err := checkDocs(t.Context(), app, goBinary, build); err == nil || !strings.Contains(err.Error(), "SKILL.md:1:") {
		t.Fatalf("accepted retired framework call: %v", err)
	}
}

func TestDocsRejectsActiveDirectorySymlinks(t *testing.T) {
	for _, name := range []string{".claude", ".claude/skills", ".claude/skills/workflow", ".claude/skills/workflow/references"} {
		t.Run(name, func(t *testing.T) {
			app, _, goBinary, build := documentationFixture(t, "match")
			target := t.TempDir()
			putDocumentation(t, target, "SKILL.md", "Anvil guides: `missing`\n")
			putDocumentation(t, target, "skills/workflow/SKILL.md", "Anvil guides: `missing`\n")
			link := filepath.Join(app, name)
			if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			if err := checkDocs(t.Context(), app, goBinary, build); err == nil || !strings.Contains(err.Error(), "active documentation: a symlink") {
				t.Fatalf("active symlink bypassed instructions: %v", err)
			}
		})
	}
}

func TestDocsCommandUsage(t *testing.T) {
	for _, args := range [][]string{{"docs"}, {"docs", "write"}, {"docs", "check", "--write"}, {"docs", "check", "--version", "v0.1.1"}, {"docs", "check", "unexpected"}} {
		if err := run(t.Context(), args, io.Discard, io.Discard); cli.Status(err) != cli.InvalidUsage {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if err := checkDocs(t.Context(), t.TempDir(), "go", frameworkinfo.Build{}); err == nil || !strings.Contains(err.Error(), "Go module") {
		t.Fatal(err)
	}
}
