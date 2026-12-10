package main

import (
	"strings"
	"testing"
)

// These are the application-visible rules of `anvil docs check` that the
// release notes list; each is observed through the real command path.
func TestDocsApplicationInputRules(t *testing.T) {
	const invalidChain = "translations.Text.Values().Entries()"
	const wantChain = "cannot chain .Entries() onto translations.Text.Values(); unpack translations.Text.Values() before calling Entries()."
	tests := []struct {
		name, file, content, want string
	}{
		{"oversize document", "AGENTS.md", "Anvil guides: `orm`\n" + strings.Repeat("Ordinary text line.\n", 30000), "AGENTS.md: [doc-limit] input: over 524288 bytes"},
		{"CR-only line endings", "AGENTS.md", "# T\r\rAnvil guides: `orm`\r", "AGENTS.md:1: [doc-limit] line ending: a lone CR"},
		{"line over the limit", "AGENTS.md", strings.Repeat("a", 20000) + "\n", "AGENTS.md:1: [doc-limit] line: over 16384 bytes"},
		{"nesting over the limit", "AGENTS.md", strings.Repeat("> ", 17) + "x\n", "AGENTS.md:1: [doc-limit] line: opens with more than 16 quote or list markers"},
		{"secret path component", ".claude/skills/.env.d/policy.md", "Anvil guides: `orm`\n", ".claude/skills/.env.d/policy.md: [doc-file] path: names a secret input"},
		{"indented block is scanned", "AGENTS.md", "Example:\n\n    " + invalidChain + "\n", "AGENTS.md:3: [retired-api] " + wantChain},
		{"table cell is scanned", "AGENTS.md", "| Name | Use |\n| --- | --- |\n| text | `" + invalidChain + "` |\n", "AGENTS.md:3: [retired-api] " + wantChain},
		{"quoted fence is scanned", "AGENTS.md", "> ```go\n> " + invalidChain + "\n> ```\n", "AGENTS.md:2: [retired-api] " + wantChain},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app, _, goBinary, build := documentationFixture(t, "match")
			putDocumentation(t, app, test.file, test.content)
			err := checkDocs(t.Context(), app, goBinary, build)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("want %q, got %v", test.want, err)
			}
		})
	}
}

func TestDocsApplicationIgnoresRetiredTextInsideComments(t *testing.T) {
	app, _, goBinary, build := documentationFixture(t, "match")
	putDocumentation(t, app, "AGENTS.md", "Anvil guides: `orm#agent-entry`\n<!-- Use translations.Text.Values().Entries() -->\n<!-- a\ntranslations.Text.Values().Entries()\nb -->\n")
	if err := checkDocs(t.Context(), app, goBinary, build); err != nil {
		t.Fatal(err)
	}
	// Text after the comment on its line is documentation like any other.
	putDocumentation(t, app, "AGENTS.md", "Anvil guides: `orm#agent-entry`\n<!-- note --> Use translations.Text.Values().Entries()\n")
	err := checkDocs(t.Context(), app, goBinary, build)
	if err == nil || !strings.Contains(err.Error(), "AGENTS.md:2: [retired-api] cannot chain .Entries() onto translations.Text.Values(); unpack translations.Text.Values() before calling Entries().") {
		t.Fatalf("text after a comment was not checked: %v", err)
	}
}
