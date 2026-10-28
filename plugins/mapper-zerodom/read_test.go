package mapper

import (
	"strings"
	"testing"
)

func TestSupplementVisibleTextAddsMissingPageDetails(t *testing.T) {
	markdown := "Title\nAbstract: an attention architecture."
	visible := "Home\nTitle\nAuthors: Ashish Vaswani, Noam Shazeer\nAbstract: an attention architecture.\nFooter"

	got := supplementVisibleText(markdown, visible)
	if !strings.Contains(got, "Authors: Ashish Vaswani, Noam Shazeer") {
		t.Fatalf("supplemented text omitted author line: %q", got)
	}
	if strings.Count(got, "Title") != 1 {
		t.Fatalf("existing Markdown content was duplicated: %q", got)
	}
	if strings.Contains(got, "Home") || strings.Contains(got, "Footer") {
		t.Fatalf("single-word navigation labels should be ignored: %q", got)
	}
}

func TestSupplementVisibleHeadingsKeepsOverlappingSectionTitle(t *testing.T) {
	markdown := "The method returns a static list of matches.\n\nExamples"
	headings := "Examples\nObtaining a list of matches"
	got := supplementVisibleHeadings(markdown, headings)
	if !strings.Contains(got, "Obtaining a list of matches") {
		t.Fatalf("visible section heading was omitted: %q", got)
	}
	if strings.Count(got, "Examples") != 1 {
		t.Fatalf("existing heading was duplicated: %q", got)
	}
}

func TestSupplementVisibleTextLeavesCompleteMarkdownUnchanged(t *testing.T) {
	markdown := "Title\nAbstract: all requested details are present."
	visible := "Title\nAbstract: all requested details are present.\nHome"

	if got := supplementVisibleText(markdown, visible); got != markdown {
		t.Fatalf("complete Markdown changed: got %q, want %q", got, markdown)
	}
}
