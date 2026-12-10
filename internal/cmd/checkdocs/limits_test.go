package main

import (
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/internal/docsource/markdown"
)

func filler(bytes int) string {
	return "# Record\n\n" + strings.Repeat("Ordinary historical text line.\n", bytes/31)
}

func TestRepositoryAppliesOneSizeRulePerPath(t *testing.T) {
	tests := []struct {
		name, path, content, want string
	}{
		{"changelog above the guide limit is a record", "CHANGELOG.md", filler(markdown.MaxDocumentBytes + 100<<10), ""},
		{"changelog above the record limit", "CHANGELOG.md", filler(markdown.MaxRecordBytes + 1<<10), "CHANGELOG.md: [doc-limit] input: over 1572864 bytes"},
		{"guide above the guide limit", "docs/guides/big.md", filler(markdown.MaxDocumentBytes + 1<<10), "docs/guides/big.md: [doc-limit] input: over 524288 bytes"},
		{"skill above the guide limit", ".claude/skills/x/SKILL.md", filler(markdown.MaxDocumentBytes + 1<<10), ".claude/skills/x/SKILL.md: [doc-limit] input: over 524288 bytes"},
		{"other doc above the guide limit", "docs/other/big.md", filler(markdown.MaxDocumentBytes + 1<<10), "docs/other/big.md: [doc-limit] input: over 524288 bytes"},
		{"deep nesting in a record", "CHANGELOG.md", strings.Repeat("> ", 17) + "x\n", "CHANGELOG.md:1: [doc-limit] line: opens with more than 16 quote or list markers"},
		{"CR-only endings", "docs/guides/cr.md", "# T\r\rText\r", "docs/guides/cr.md:1: [doc-limit] line ending: a lone CR"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := testRepository(t)
			writeTestFile(t, root, test.path, test.content)
			err := checkRepository(root)
			if test.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("want %q, got %v", test.want, err)
			}
		})
	}
}
