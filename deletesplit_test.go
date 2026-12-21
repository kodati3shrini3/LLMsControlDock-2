// Package main tells Go that this test belongs to the same program as delete.go.
package main

import ( // import lists the packages this test uses.
	"errors"        // Making an error to word.
	"net/http"      // Status codes.
	"net/url"       // The form values.
	"os"            // Making a file that blocks a folder.
	"path/filepath" // Building the blocked path.
	"strings"       // Searching the notes.
	"testing"       // The test framework.
	"time"          // Times for the snapshots.
) // end of the import list

// TestConfirmStep checks every combination for the confirm button: only an unloaded model with the typed word is deleted.
func TestConfirmStep(t *testing.T) {
	// Each case: loaded, word typed, and what must happen.
	cases := []struct {
		// loaded says whether Ollama has the model in memory now.
		loaded bool
		// wordOK says whether the word was typed.
		wordOK bool
		// want is the step.
		want string
	}{
		{false, true, stepDelete},
		{false, false, stepWarnMismatch},
		{true, true, stepBusy},
		{true, false, stepBusy},
	}
	// Each case.
	for _, c := range cases {
		// Ask.
		if got := confirmStep(c.loaded, c.wordOK); got != c.want {
			// Report it.
			t.Errorf("loaded %v word %v: got %q, want %q", c.loaded, c.wordOK, got, c.want)
		} // end of the check
	} // end of the loop
} // end of TestConfirmStep

// TestForceStep checks every combination for the force button: only the exact name deletes.
func TestForceStep(t *testing.T) {
	// Each case: loaded, typed text, and what must happen.
	cases := []struct {
		// loaded says whether Ollama has the model in memory now.
		loaded bool
		// typed is what the person typed.
		typed string
		// want is the step.
		want string
	}{
		{true, "m:1", stepDelete},
		{false, "m:1", stepDelete},
		{true, "M:1", stepBusyMismatch},
		{true, "m:1 ", stepBusyMismatch},
		{true, "", stepBusyMismatch},
		{false, "delete", stepWarn},
		{false, "", stepWarn},
	}
	// Each case.
	for _, c := range cases {
		// Ask.
		if got := forceStep(c.loaded, c.typed, "m:1"); got != c.want {
			// Report it.
			t.Errorf("loaded %v typed %q: got %q, want %q", c.loaded, c.typed, got, c.want)
		} // end of the check
	} // end of the loop
} // end of TestForceStep

// TestSnapPlanWords checks the sentence and the class for each situation.
func TestSnapPlanWords(t *testing.T) {
	// Each case: the plan, a part that must be in the text, and the class.
	cases := []struct {
		// plan is what the backend found.
		plan snapshotPlan
		// has is a part of the text.
		has string
		// class is ok or warn.
		class string
	}{
		{snapshotPlan{NoFolder: true, FolderNote: "NOTE-X"}, "NOTE-X", "warn"},
		{snapshotPlan{Unreadable: true}, "Could not read", "warn"},
		{snapshotPlan{Count: 0}, "no tuned inference parameters", "ok"},
		{snapshotPlan{Count: 3}, "snapshot of its 3 inference parameter(s)", "ok"},
		{snapshotPlan{NoFolder: true, Unreadable: true, Count: 2}, "no history folder", "warn"},
	}
	// Each case.
	for _, c := range cases {
		// Word it.
		text, class := snapPlanWords(c.plan)
		// Check both answers.
		if !strings.Contains(text, c.has) || class != c.class {
			// Report it.
			t.Errorf("%+v: got %q (%s)", c.plan, text, class)
		} // end of the check
	} // end of the loop
} // end of TestSnapPlanWords

// TestDonePage checks the words on the page after a delete that worked.
func TestDonePage(t *testing.T) {
	// The model.
	m := installedModel{Name: "m:1", Size: 2_000_000_000}
	// A clean delete: no note, no error, the file is named.
	p := donePage(m, deleteRun{SnapFile: "f.json"})
	// Check it.
	if p.Kind != "done" || p.Model != "m:1" || p.Note != "" || p.SnapErr != "" || p.SnapFile != "f.json" || p.SizeText == "" {
		// Report it.
		t.Errorf("clean: %+v", p)
	} // end of the clean check
	// Ollama did not tell the parameters.
	if p := donePage(m, deleteRun{SnapUnreadable: true}); !strings.Contains(p.SnapErr, "could not tell") {
		// Report it.
		t.Errorf("unreadable: %q", p.SnapErr)
	} // end of the unreadable check
	// The store failed: its reason is shown as it is.
	if p := donePage(m, deleteRun{SnapErr: "disk full"}); p.SnapErr != "disk full" {
		// Report it.
		t.Errorf("store error: %q", p.SnapErr)
	} // end of the store check
	// The list of deleted models could not be saved: the note says so, with the reason.
	if p := donePage(m, deleteRun{RememberErr: errors.New("no room")}); !strings.Contains(p.Note, "no Restore row") || !strings.Contains(p.Note, "no room") {
		// Report it.
		t.Errorf("remember error: %q", p.Note)
	} // end of the note check
} // end of TestDonePage

// TestSnapViews checks that the snapshots keep their order and their facts.
func TestSnapViews(t *testing.T) {
	// No snapshots: no views.
	if v := snapViews(nil); len(v) != 0 {
		// Report it.
		t.Errorf("got %d views for none", len(v))
	} // end of the empty check
	// Two snapshots, newest first.
	list := []paramSnapshot{
		{Model: "m:1", DeletedAt: time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC), Digest: "d2", Size: 2, Parameters: []snapParam{{Name: "temperature", Value: "0"}}},
		{Model: "m:1", DeletedAt: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC), Digest: "d1", Size: 1},
	}
	// Turn them.
	v := snapViews(list)
	// The order and the facts.
	if len(v) != 2 || v[0].Digest != "d2" || v[1].Digest != "d1" || len(v[0].Params) != 1 || v[0].When == "" {
		// Report it.
		t.Errorf("got %+v", v)
	} // end of the check
} // end of TestSnapViews

// TestForgetTellsWhenTheListCannotBeSaved checks that a failed save is told as an error and is not shown as done.
func TestForgetTellsWhenTheListCannotBeSaved(t *testing.T) {
	// A plain file, so that a folder cannot be made below it.
	blocker := filepath.Join(t.TempDir(), "file")
	// Create it.
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		// Stop the test.
		t.Fatal(err)
	} // end of the file check
	// A list that remembers one model and saves to the blocked place.
	store := &deletedStore{path: filepath.Join(blocker, "sub", "list.json"), items: []deletedModel{{Name: "alpha:1b"}}}
	// A token of the right length.
	token := strings.Repeat("a", 32)
	// The handlers; only forget is used, and Ollama is not asked.
	_, _, _, _, forget, _ := deleteHandlers(ollamaAddress{}, token, store, &historyStore{})
	// Press forget as the page's own form would.
	res := post(t, forget, "/restore/forget", url.Values{"token": {token}, "model": {"alpha:1b"}}, fromThisPage)
	// The answer must be an error, with its reason.
	body := bodyOf(res)
	// Check it.
	if res.StatusCode != http.StatusInternalServerError || !strings.Contains(body, "could not be created") {
		// Report it.
		t.Errorf("status %d, body %.200s", res.StatusCode, body)
	} // end of the check
} // end of TestForgetTellsWhenTheListCannotBeSaved
