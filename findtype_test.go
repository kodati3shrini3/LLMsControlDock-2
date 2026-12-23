// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages these tests use.
	// context is needed by the reader.
	"context"
	// strings builds the fake pages.
	"strings"
	// testing is Go's test framework.
	"testing"
) // end of imports

// detailPage builds a small detail page with the rows written the way ollama.com writes them.
func detailPage(rows ...string) string {
	// The page text.
	var b strings.Builder
	// Rows come as name, value pairs.
	for i := 0; i+1 < len(rows); i += 2 {
		// One row.
		b.WriteString(`<div class="text-neutral-600 sm:text-black">` + rows[i] + "</div>\n <div class=\"sm:hidden font-mono font-medium py-1\">\n    " + rows[i+1] + "</div>\n")
	} // end of the rows
	// The page.
	return b.String()
} // end of detailPage

// TestParseModelType checks the three answers: mixture of experts, dense and not known.
func TestParseModelType(t *testing.T) {
	// Each page with its expected type.
	cases := map[string]modelType{
		// A mixture of experts.
		detailPage("general.architecture", "qwen3moe", "qwen3moe.expert_count", "128", "qwen3moe.expert_used_count", "8"): {Kind: "moe"},
		// Dense: an architecture and no expert count.
		detailPage("general.architecture", "qwen3", "qwen3.block_count", "28"): {Kind: "dense"},
		// Zero experts is dense.
		detailPage("general.architecture", "x", "x.expert_count", "0"): {Kind: "dense"},
		// An unreadable count is not guessed about.
		detailPage("general.architecture", "x", "x.expert_count", "many"): {},
		// The word alone, outside the rows, means nothing.
		"<p>a mixture-of-experts family, expert_count</p>": {},
	} // end of the cases
	// Check each.
	for page, want := range cases {
		// Read it.
		if got := parseModelType(page); got != want {
			// Report it.
			t.Errorf("got %+v, want %+v", got, want)
		} // end of the check
	} // end of the cases
} // end of TestParseModelType

// TestAddModelTypes checks the reading through a fake website, the choice of size tags and the marking.
func TestAddModelTypes(t *testing.T) {
	// Two sizes: one with pages, one without.
	fakeSite(t, map[string]string{
		// The version page with its model link.
		"/library/fam:30b": `<a href="/library/fam:30b/blobs/abc123">
              model
            </a>`,
		// Its detail page.
		"/library/fam:30b/blobs/abc123": detailPage("general.architecture", "m", "m.expert_count", "4"),
	}) // end of the fake site
	// The versions of the model.
	tags := []siteTag{{Tag: "fam:30b"}, {Tag: "fam:1b"}, {Tag: "fam:30b-q4_K_M"}, {Tag: "fam:latest"}, {Tag: "fam:cloud"}}
	// A result with two listed versions.
	r := resultView{Versions: []versionView{{Tag: "fam:30b"}, {Tag: "fam:30b-q4_K_M"}}}
	// Read the types.
	addModelTypes(context.Background(), &r, tags)
	// Smallest first; the missing one is not known.
	if len(r.Types) != 2 || r.Types[0].Size != "1b" || r.Types[0].Type.Kind != "" || r.Types[1].Type.Kind != "moe" {
		// Report them.
		t.Fatalf("types = %+v", r.Types)
	} // end of the type check
	// Only the checked version is marked.
	if r.Versions[0].Type.Kind != "moe" || r.Versions[1].Type.Kind != "" {
		// Report them.
		t.Errorf("versions = %+v", r.Versions)
	} // end of the version check
} // end of TestAddModelTypes

// TestTypeBadges checks the labels next to the model name.
func TestTypeBadges(t *testing.T) {
	// Both kinds in one family.
	mixed := []sizeType{{Size: "1b", Type: modelType{Kind: "dense"}}, {Size: "30b", Type: modelType{Kind: "moe"}}}
	// Each label names its sizes.
	if got := typeBadges(mixed, 0); len(got) != 2 || got[0] != (typeBadge{Kind: "dense", Sizes: "1b"}) || got[1] != (typeBadge{Kind: "moe", Sizes: "30b"}) {
		// Report them.
		t.Errorf("mixed = %+v", got)
	} // end of the mixed check
	// One kind needs no sizes.
	if got := typeBadges(mixed[1:], 0); len(got) != 1 || got[0] != (typeBadge{Kind: "moe"}) {
		// Report it.
		t.Errorf("single = %+v", got)
	} // end of the single check
	// With sizes left unchecked the label says which were checked.
	if got := typeBadges(mixed[1:], 2); got[0].Sizes != "30b" {
		// Report it.
		t.Errorf("skipped = %+v", got)
	} // end of the skipped check
} // end of TestTypeBadges
