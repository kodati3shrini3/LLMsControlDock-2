// Package main tells Go that this test belongs to the same program as gear.go.
package main

import ( // import lists the packages this test uses.
	"net/http" // The status codes.
	"strings"  // Searching the detail text.
	"testing"  // The test framework.
) // end of the import list

// TestGearLookPage checks which page each answer of the backend's look at a model gives.
func TestGearLookPage(t *testing.T) {
	// Each case: the backend's answer and what must come out.
	cases := []struct {
		// name says what the case is.
		name string
		// res is the backend's answer.
		res gearLook
		// kind is the page that must be shown.
		kind string
		// status is the status code of that page.
		status int
		// ok is true when no page is needed.
		ok bool
	}{
		{"readable", gearLook{Outcome: outcomeOK}, "", 0, true},
		{"read failed", gearLook{Outcome: outcomeReadFailed, Detail: "no answer"}, "error", http.StatusBadGateway, false},
		{"not installed", gearLook{Outcome: outcomeNotInstalled}, "notinstalled", http.StatusOK, false},
		{"loaded", gearLook{Outcome: outcomeLoaded}, "loaded", http.StatusOK, false},
		{"refused", gearLook{Outcome: outcomeRefused, Status: 500}, "error", http.StatusBadGateway, false},
	}
	// Each case.
	for _, c := range cases {
		// Work out the page.
		page, status, ok := gearLookPage("m", c.res)
		// The three answers must match.
		if page.Kind != c.kind || status != c.status || ok != c.ok {
			// Report it.
			t.Errorf("%s: got kind %q status %d ok %v, want %q %d %v", c.name, page.Kind, status, ok, c.kind, c.status, c.ok)
		} // end of the check
	} // end of the case loop
	// The refusal names the code Ollama gave.
	page, _, _ := gearLookPage("m", gearLook{Outcome: outcomeRefused, Status: 500})
	// The code must be in the text.
	if !strings.Contains(page.Detail, "status 500") {
		// Report it.
		t.Errorf("the refusal does not name the status: %q", page.Detail)
	} // end of the code check
	// The model name is kept on every page.
	if page.Model != "m" {
		// Report it.
		t.Errorf("the model name was lost: %q", page.Model)
	} // end of the name check
} // end of TestGearLookPage

// TestGearSavePage checks which page each answer of the backend's save gives.
func TestGearSavePage(t *testing.T) {
	// The facts, and what the review worked out.
	f := gearFacts{Model: "m"}
	// The checked form: one row, so the saved page can be told from the others.
	c := gearChecked{rows: []settingRow{{Key: "temperature"}}, page: gearPage{Model: "m"}}
	// Each case: the backend's answer and what must come out.
	cases := []struct {
		// name says what the case is.
		name string
		// res is the backend's answer.
		res gearSaveRun
		// kind is the page that must be shown.
		kind string
		// status is the status code of that page.
		status int
	}{
		{"saved", gearSaveRun{Outcome: outcomeOK}, "done", http.StatusOK},
		{"read failed", gearSaveRun{Outcome: outcomeReadFailed, Detail: "no answer"}, "error", http.StatusBadGateway},
		{"refused", gearSaveRun{Outcome: outcomeRefused, Status: 400, Text: "bad value"}, "error", http.StatusBadGateway},
		{"check failed", gearSaveRun{Outcome: outcomeCheckFailed}, "error", http.StatusBadGateway},
		{"mismatch", gearSaveRun{Outcome: outcomeMismatch}, "mismatch", http.StatusOK},
	}
	// Each case.
	for _, tc := range cases {
		// Work out the page.
		page, status := gearSavePage(f, c, tc.res)
		// The kind and the status must match.
		if page.Kind != tc.kind || status != tc.status {
			// Report it.
			t.Errorf("%s: got kind %q status %d, want %q %d", tc.name, page.Kind, status, tc.kind, tc.status)
		} // end of the check
		// The model name is kept on every page.
		if page.Model != "m" {
			// Report it.
			t.Errorf("%s: the model name was lost: %q", tc.name, page.Model)
		} // end of the name check
	} // end of the case loop
	// Ollama's own words are shown when it gave any.
	page, _ := gearSavePage(f, c, gearSaveRun{Outcome: outcomeRefused, Status: 400, Text: "bad value"})
	// Both the code and the words.
	if !strings.Contains(page.Detail, "status 400") || !strings.Contains(page.Detail, "Ollama said: bad value") {
		// Report it.
		t.Errorf("the refusal text is incomplete: %q", page.Detail)
	} // end of the text check
	// A saved page lists what changed.
	page, _ = gearSavePage(f, gearChecked{rows: []settingRow{{Key: "temperature", After: "0.5"}}, page: gearPage{Model: "m"}}, gearSaveRun{Outcome: outcomeOK})
	// The changed row must be there.
	if len(page.Changed) != 1 {
		// Report it.
		t.Errorf("the saved page lists %d changed rows, want 1", len(page.Changed))
	} // end of the list check
} // end of TestGearSavePage

// TestGearTipsCoverEverySetting checks that the help bubbles hold the fixed ones and one for each setting.
func TestGearTipsCoverEverySetting(t *testing.T) {
	// Build them.
	tips := gearTips()
	// The fixed ones.
	for key := range gearTipKeys {
		// Each must be there.
		if _, ok := tips[key]; !ok {
			// Report it.
			t.Errorf("no bubble for %q", key)
		} // end of the check
	} // end of the fixed loop
	// One for each setting.
	for _, spec := range settingSpecs {
		// Each must be there.
		if _, ok := tips[spec.Key]; !ok {
			// Report it.
			t.Errorf("no bubble for the setting %q", spec.Key)
		} // end of the check
	} // end of the setting loop
} // end of TestGearTipsCoverEverySetting
