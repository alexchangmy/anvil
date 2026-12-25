package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepositoryChecks(t *testing.T) {
	tests := []struct {
		name      string
		change    func(t *testing.T, root string)
		wantError string
	}{
		{
			name:   "valid repository",
			change: func(t *testing.T, root string) {},
		},
		{
			name: "stale compiled guide fence",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "tests/fixtures/consumer/example/example.go", "package example\n// doc-example:begin value\nvar Value = 1\n// doc-example:end value\n")
				writeTestFile(t, root, "docs/guides/example.md", "<!-- compiled-source: tests/fixtures/consumer/example/example.go#value -->\n```go\nvar Value = 2\n```\n")
			},
			wantError: "compiled source differs from the displayed block",
		},
		{
			name: "unbound recipe fence",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "docs/guides/example.md", "<a id=\"recipe-read\"></a>\n## Read\n```go\nvar Value = 1\n```\n")
			},
			wantError: "block has no compiled source",
		},
		{
			name: "missing linked document",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "README.md", "[Missing](missing.md)\n")
			},
			wantError: `local link "missing.md"`,
		},
		{
			name: "existing link outside repository",
			change: func(t *testing.T, root string) {
				writeTestFile(t, filepath.Dir(root), "outside.md", "# Outside\n")
				writeTestFile(t, root, "README.md", "[Inside](docs/guides/next.md)\n[Outside](../outside.md)\n")
			},
			wantError: `local link "../outside.md": targets a file outside the repository root`,
		},
		{
			name: "fixture version drift",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "tests/fixtures/consumer/go.mod", "module example.test/consumer\n\ngo 1.19.0\n")
			},
			wantError: "[fixture-go-version] go directive: 1.19.0 where the root go.mod requires",
		},
		{
			name: "missing fixture Go requirement",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "tests/fixtures/consumer/go.mod", "module example.test/consumer\n")
			},
			wantError: "go.mod: no go directive",
		},
		{
			name: "release section without what needs a look",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "CHANGELOG.md", "# Changelog\n\n## v1.7.0 — 2027-01-02\n\nText only.\n")
			},
			wantError: "CHANGELOG.md:3: [changelog-shape] section v1.7.0: does not say what needs a look",
		},
		{
			name: "remote links fragments and fenced examples",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "README.md", "# Section\n\n[Go](https://go.dev/)\n[Section](#section)\n```markdown\n[Example](not-created.md)\n```\n~~~markdown\n[Example](also-not-created.md)\n~~~\n")
			},
		},
		{
			name:      "a dead fragment of the same document",
			change:    func(t *testing.T, root string) { writeTestFile(t, root, "README.md", "# Section\n\n[Gone](#nope)\n") },
			wantError: `README.md:3: [anchor-missing] anchor "nope" of README.md`,
		},
		{
			name: "a dead fragment of another document",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "docs/usage.md", "# Usage\n")
				writeTestFile(t, root, "README.md", "[Gone](docs/usage.md#nothere)\n")
			},
			wantError: `README.md:1: [anchor-missing] anchor "nothere" of docs/usage.md`,
		},
		{
			name: "inline generics are code rather than links",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "README.md", "Use `NewIDAt[User](clock.Now())` and ``literal ` [not](a-link) ``. [Guide](docs/guides/index.md)\n")
			},
		},
		{
			name: "inline code does not hide missing links",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "README.md", "`New[T](arg)` [Missing](missing.md)\n")
			},
			wantError: `local link "missing.md"`,
		},
		{
			name: "relative encoded path and fragment",
			change: func(t *testing.T, root string) {
				writeTestFile(t, root, "docs/usage guide.md", "# Usage\n")
				writeTestFile(t, root, "docs/guides/next.md", "[Usage](../usage%20guide.md#usage)\n")
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			root := testRepository(t)
			test.change(t, root)
			err := checkRepository(root)
			if test.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("expected error containing %q, got %v", test.wantError, err)
			}
		})
	}
}

func testRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	// Synthetic module files are read as data; they are never built or installed.
	writeTestFile(t, root, "go.mod", "module example.test/framework\n\ngo 1.20.0\n")
	writeTestFile(t, root, "tests/fixtures/consumer/go.mod", "module example.test/consumer\n\ngo 1.20.0\n")
	writeTestFile(t, root, "README.md", "[Guide](docs/guides/index.md)\n")
	writeTestFile(t, root, "docs/guides/index.md", "# Guides\n[Next](next.md)\n")
	writeTestFile(t, root, "docs/guides/next.md", "# Next\n")
	return root
}

func writeTestFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTeachingLinksCannotTargetHistory(t *testing.T) {
	for _, source := range []string{"docs/guides/example.md", ".claude/skills/example/SKILL.md"} {
		for _, target := range []string{"docs/evidence/example.md", "CHANGELOG.md"} {
			for _, reference := range []bool{false, true} {
				root := testRepository(t)
				writeTestFile(t, root, target, "# History\n")
				relative, err := filepath.Rel(filepath.Dir(filepath.Join(root, source)), filepath.Join(root, target))
				if err != nil {
					t.Fatal(err)
				}
				text := "[Example](" + relative + ")\n"
				if reference {
					text = "[Example][owner]\n\n[owner]: " + relative + "\n"
				}
				writeTestFile(t, root, source, text)
				err = checkRepository(root)
				if err == nil || !strings.Contains(err.Error(), "targets historical material;") {
					t.Fatalf("%s -> %s: %v", source, target, err)
				}
			}
		}
	}
}

func TestGoInputsAlsoChecksBindings(t *testing.T) {
	root := t.TempDir()
	guide := filepath.Join(root, "docs/guides/example.md")
	if err := os.MkdirAll(filepath.Dir(guide), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(guide, []byte("# Example\n\n```go\nvar Value = 1\n```\n"), 0644); err != nil {
		t.Fatal(err)
	}
	inputs := filepath.Join(root, "inputs.json")
	if err := os.WriteFile(inputs, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(root, inputs); err == nil || !strings.Contains(err.Error(), "example.md:3: [doc-binding] Go block has no compiled source;") {
		t.Fatalf("input mode escaped binding checks: %v", err)
	}
}
