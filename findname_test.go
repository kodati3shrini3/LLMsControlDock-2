// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages these tests use.
	// httptest makes a request without a network.
	"net/http/httptest"
	// url builds the empty Ollama address.
	"net/url"
	// strings builds and checks text.
	"strings"
	// testing is Go's test framework.
	"testing"
) // end of imports

// nameForm returns a form reader over fixed values, as the search handler would see them.
func nameForm(v map[string]string) func(string) string {
	// Look the field up.
	return func(k string) string { return v[k] }
} // end of nameForm

// TestNameSearchClearsTicks checks that a typed name clears every tick and orders newest first, keeping the machine figures.
func TestNameSearchClearsTicks(t *testing.T) {
	// A form with a name and many ticks.
	sel, problems := parseFindForm(nameForm(map[string]string{"name_q": " Qwen, ,Nemotron ", "ab_chat": "on", "ab_tools": "on", "sz_small": "on", "dom_code": "on", "sort": "name", "disk_gb": "100", "mem_gb": "16"}))
	// Nothing wrong was typed.
	if len(problems) != 0 {
		// Report them.
		t.Fatalf("problems: %v", problems)
	} // end of the problem check
	// Two lower-case names.
	if strings.Join(sel.Terms, "|") != "qwen|nemotron" {
		// Report them.
		t.Errorf("terms = %q", sel.Terms)
	} // end of the terms check
	// No tick is left.
	if sel.Chat || len(sel.Abilities)+len(sel.Sizes)+len(sel.Contexts)+len(sel.Domains) != 0 {
		// Report the selection.
		t.Errorf("ticks were not cleared: %+v", sel)
	} // end of the tick check
	// Newest first, and the machine figures stay.
	if sel.Sort != "updated" || sel.DiskGB != 100 || sel.MemGB != 16 {
		// Report the selection.
		t.Errorf("sort or machine figures wrong: %+v", sel)
	} // end of the sort check
} // end of TestNameSearchClearsTicks

// TestEmptyNameKeepsTicks checks that an empty box, or only commas, leaves the tick search as it was.
func TestEmptyNameKeepsTicks(t *testing.T) {
	// Both kinds of empty entry.
	for _, typed := range []string{"", "   ", " , ,"} {
		// A form with one tick.
		sel, _ := parseFindForm(nameForm(map[string]string{"name_q": typed, "ab_chat": "on"}))
		// The tick stays and there are no names.
		if !sel.Chat || len(sel.Terms) != 0 {
			// Report the case.
			t.Errorf("%q changed the selection: %+v", typed, sel)
		} // end of the check
	} // end of the cases
} // end of TestEmptyNameKeepsTicks

// TestNameSearchLimits checks that too long an entry and too many names are refused.
func TestNameSearchLimits(t *testing.T) {
	// One character over the limit, and one name over the limit.
	for _, typed := range []string{strings.Repeat("a", maxNameRunes+1), "a,b,c,d,e,f"} {
		// Read the form.
		_, problems := parseFindForm(nameForm(map[string]string{"name_q": typed}))
		// A problem must be reported.
		if len(problems) != 1 {
			// Report the case.
			t.Errorf("%d characters: problems = %v", len(typed), problems)
		} // end of the check
	} // end of the cases
} // end of TestNameSearchLimits

// TestNameSearchMatches checks part-of-name matching without capitals, for local and cloud-only models.
func TestNameSearchMatches(t *testing.T) {
	// A small library.
	models := []siteModel{
		// An older local match.
		{Name: "qwen2", Updated: "1 year ago", Sizes: []string{"7b"}},
		// Not a match.
		{Name: "mistral", Updated: "1 day ago", Sizes: []string{"7b"}},
		// A newer local match.
		{Name: "qwen3", Updated: "2 weeks ago", Sizes: []string{"8b"}},
		// A cloud-only match.
		{Name: "Qwen-cloud", Cloud: true},
	} // end of the library
	// Search for the family.
	sel, _ := parseFindForm(nameForm(map[string]string{"name_q": "QWEN"}))
	// The local models.
	got, _, _ := findCandidates(models, sel)
	// Newest first.
	if len(got) != 2 || got[0].Name != "qwen3" || got[1].Name != "qwen2" {
		// Report them.
		t.Errorf("local matches = %+v", got)
	} // end of the local check
	// The cloud models.
	cloud, _ := findCloudModels(models, sel)
	// Only the matching one.
	if len(cloud) != 1 || cloud[0].Name != "Qwen-cloud" {
		// Report them.
		t.Errorf("cloud matches = %+v", cloud)
	} // end of the cloud check
	// The result says why it is listed.
	if why := qualifyReasons(got[0], sel); len(why) != 1 || why[0] != "Name contains: qwen" {
		// Report the reasons.
		t.Errorf("reasons = %v", why)
	} // end of the reason check
} // end of TestNameSearchMatches

// TestNameSearchPage checks the whole request: the box keeps its text, the ticks come back cleared, and typed markup is escaped.
func TestNameSearchPage(t *testing.T) {
	// The page with no search kept.
	s := newFindSite(ollamaAddress{URL: &url.URL{}}, "tok", nil)
	// A selection made from a hostile entry.
	sel, _ := parseFindForm(nameForm(map[string]string{"name_q": `"><script>x</script>`, "ab_chat": "on"}))
	// The page data.
	data := s.pageFor(httptest.NewRequest("GET", "/findllm", nil), findView{sel: sel, searched: true})
	// Draw it.
	var b strings.Builder
	// A drawing error fails the test.
	if err := s.page.Execute(&b, data); err != nil {
		// Report it.
		t.Fatal(err)
	} // end of the draw check
	// The page text.
	page := b.String()
	// The markup must not appear as markup.
	if strings.Contains(page, "<script>x</script>") {
		// Report it.
		t.Error("typed markup was not escaped")
	} // end of the escape check
	// The box and the advice are there, and Chat is not ticked.
	if !strings.Contains(page, `name="name_q"`) || !strings.Contains(page, "No model name in the official library") || strings.Contains(page, `name="ab_chat" checked`) {
		// Report it.
		t.Error("the name box, the advice or the cleared tick is wrong")
	} // end of the content check
} // end of TestNameSearchPage
