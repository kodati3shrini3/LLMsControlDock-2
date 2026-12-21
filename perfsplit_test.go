// Package main tells Go that this test belongs to the same program as perfpage.go.
package main

import ( // import lists the packages this test uses.
	"strings" // Searching the notes.
	"testing" // The test framework.
) // end of the import list

// TestJudgeModel checks which models may be tested and how, and what is shown when one may not.
func TestJudgeModel(t *testing.T) {
	// Each case: the model, what is loaded, and what must come out.
	cases := []struct {
		// name says what the case is.
		name string
		// caps are the capabilities Ollama reports.
		caps []string
		// loaded are the models in memory.
		loaded []loadedModel
		// ok is true when the model may be tested.
		ok bool
		// embedding is true for an embedding test.
		embedding bool
		// kind is the page that must be shown when not ok.
		kind string
	}{
		{"chat model", []string{"completion"}, nil, true, false, ""},
		{"multimodal model", []string{"completion", "vision"}, nil, true, false, ""},
		{"embedding model", []string{"embedding"}, nil, true, true, ""},
		{"embedding wins over completion", []string{"completion", "embedding"}, nil, true, true, ""},
		{"loaded model is refused", []string{"completion"}, []loadedModel{{Name: "m:1"}}, false, false, "loaded"},
		{"unknown capabilities are refused", []string{"tools"}, nil, false, false, "unsupported"},
		{"no capabilities are refused", nil, nil, false, false, "unsupported"},
		{"loaded is checked first", []string{"tools"}, []loadedModel{{Name: "m:1"}}, false, false, "loaded"},
	}
	// Each case.
	for _, c := range cases {
		// The model as Ollama lists it.
		m := installedModel{Name: "m:1", Capabilities: c.caps}
		// Decide.
		target, page, ok := judgeModel("m:1", m, c.loaded)
		// The answer must match.
		if ok != c.ok || target.embedding != c.embedding || page.Kind != c.kind {
			// Report it.
			t.Errorf("%s: got ok %v embedding %v kind %q, want %v %v %q", c.name, ok, target.embedding, page.Kind, c.ok, c.embedding, c.kind)
		} // end of the check
		// A model that may be tested carries its name; one that may not names itself on the page.
		if ok && target.name != "m:1" || !ok && page.Model != "m:1" {
			// Report it.
			t.Errorf("%s: the model name was lost", c.name)
		} // end of the name check
	} // end of the case loop
} // end of TestJudgeModel

// TestPreviousRun checks that the newest earlier run with the same prompt is found.
func TestPreviousRun(t *testing.T) {
	// The new run uses prompt v2.
	res := perfRun{PromptVersion: "v2"}
	// Runs, newest first.
	runs := []perfRun{{PromptVersion: "v1", Model: "newest-other-prompt"}, {PromptVersion: "v2", Model: "first-match"}, {PromptVersion: "v2", Model: "older-match"}}
	// The first one with the same prompt.
	got := previousRun(runs, res)
	// It must be the second.
	if got == nil || got.Model != "first-match" {
		// Report it.
		t.Fatalf("got %+v, want first-match", got)
	} // end of the match check
	// It is a copy: changing it does not touch the list.
	got.Model = "changed"
	// The list is unchanged.
	if runs[1].Model != "first-match" {
		// Report it.
		t.Error("the result is not a copy")
	} // end of the copy check
	// No run with the same prompt: none.
	if previousRun(runs, perfRun{PromptVersion: "v9"}) != nil {
		// Report it.
		t.Error("found a run with another prompt")
	} // end of the none check
	// No runs at all: none.
	if previousRun(nil, res) != nil {
		// Report it.
		t.Error("found a run in an empty list")
	} // end of the empty check
} // end of TestPreviousRun

// TestHistorySaveNote checks the note about where results are saved.
func TestHistorySaveNote(t *testing.T) {
	// A file: the sentence names it and the number of runs kept.
	got := historySaveNote("/some/file", "ignored")
	// The parts.
	if !strings.Contains(got, "/some/file") || !strings.Contains(got, "numbers only") || strings.Contains(got, "ignored") {
		// Report it.
		t.Errorf("with a file: %q", got)
	} // end of the file check
	// No file: the reason is shown as it is.
	if got := historySaveNote("", "memory only"); got != "memory only" {
		// Report it.
		t.Errorf("without a file: %q", got)
	} // end of the reason check
} // end of TestHistorySaveNote

// TestPerfTipsCoverEveryHeading checks that every indicator has a help bubble, each with its own element name.
func TestPerfTipsCoverEveryHeading(t *testing.T) {
	// Build them.
	tips := perfTips()
	// The headings, and the loaded context column shared with the Loaded table.
	headings := append(append([]string{}, perfHeadings...), "Loaded context length")
	// One for each.
	if len(tips) != len(headings) {
		// Report it.
		t.Errorf("%d bubbles for %d headings", len(tips), len(headings))
	} // end of the count check
	// Each must exist.
	for _, h := range headings {
		// Look for it.
		if _, ok := tips[h]; !ok {
			// Report it.
			t.Errorf("no bubble for %q", h)
		} // end of the check
	} // end of the heading loop
} // end of TestPerfTipsCoverEveryHeading
