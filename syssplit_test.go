// Package main tells Go that this test belongs to the same program as syscheck.go.
package main

import ( // import lists the packages this test uses.
	"errors"        // Making a failing item.
	"io"            // Reading the pages.
	"net/http"      // Building requests.
	"net/url"       // Building form values.
	"os"            // Making a temporary file.
	"path/filepath" // Building a path in the temporary folder.
	"strings"       // Searching the results and building a form body.
	"testing"       // The test framework.
	"time"          // Waiting for the delayed stop.
) // end of the import list

// TestRemoveItems checks that each item gets its result in words, and that one failure does not stop the others.
func TestRemoveItems(t *testing.T) {
	// How many removals ran.
	ran := 0
	// Three fake items: fine, failing, fine; nothing real is touched.
	items := []uninstallItem{
		{What: "a", remove: func() error { ran++; return nil }},
		{What: "b", remove: func() error { ran++; return errors.New("busy") }},
		{What: "c", remove: func() error { ran++; return nil }},
	}
	// Remove them.
	removeItems(items)
	// All three must have been tried.
	if ran != 3 {
		// Report it.
		t.Fatalf("%d removals ran, want 3", ran)
	} // end of the count check
	// The results in words.
	if items[0].Result != "removed" || items[2].Result != "removed" {
		// Report it.
		t.Errorf("wrong results: %q, %q", items[0].Result, items[2].Result)
	} // end of the good results
	// The failure is reported honestly, with the reason.
	if !strings.HasPrefix(items[1].Result, "could not be removed completely:") || !strings.Contains(items[1].Result, "busy") {
		// Report it.
		t.Errorf("wrong failure result: %q", items[1].Result)
	} // end of the failure result
} // end of TestRemoveItems

// TestProgramGone checks that only a known path that no longer exists counts as gone.
func TestProgramGone(t *testing.T) {
	// No known path is never gone.
	if programGone("") {
		// Report it.
		t.Error("an empty path counted as gone")
	} // end of the empty check
	// A file that exists is not gone.
	file := filepath.Join(t.TempDir(), "program")
	// Make it.
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		// Stop the test.
		t.Fatal(err)
	} // end of the write
	// It exists.
	if programGone(file) {
		// Report it.
		t.Error("an existing file counted as gone")
	} // end of the existing check
	// Remove it; then it is gone.
	if err := os.Remove(file); err != nil {
		// Stop the test.
		t.Fatal(err)
	} // end of the remove
	// Now missing.
	if !programGone(file) {
		// Report it.
		t.Error("a missing file did not count as gone")
	} // end of the missing check
} // end of TestProgramGone

// TestWordAccepted checks the typed-word rule when the first-start check is off.
func TestWordAccepted(t *testing.T) {
	// A site whose monitor has the first-start check off, so the word is always needed.
	s := &sysSite{mon: &monitor{}}
	// Each typed text and whether it is accepted.
	for text, want := range map[string]bool{uninstallWord: true, "UNINSTALL": true, "  Uninstall  ": true, "": false, "uninst": false, "uninstall it": false, "delete": false} {
		// A form with that text.
		form := url.Values{"confirm": {text}}
		// A request carrying it.
		r, err := http.NewRequest(http.MethodPost, "/uninstall/confirm", strings.NewReader(form.Encode()))
		// The request must build.
		if err != nil {
			// Stop the test.
			t.Fatal(err)
		} // end of the build check
		// The form type.
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		// Read the form.
		if err := r.ParseForm(); err != nil {
			// Stop the test.
			t.Fatal(err)
		} // end of the parse
		// The rule.
		if got := s.wordAccepted(r); got != want {
			// Report it.
			t.Errorf("word %q: accepted %v, want %v", text, got, want)
		} // end of the check
	} // end of the text loop
} // end of TestWordAccepted

// TestForgetFolders checks that the monitor forgets both folders.
func TestForgetFolders(t *testing.T) {
	// A site whose store knows two folders.
	s := &sysSite{mon: &monitor{store: &settingsStore{dir: "a", stateDir: "b"}}}
	// Forget them.
	s.forgetFolders()
	// Both must be empty.
	if s.mon.store.dir != "" || s.mon.store.stateDir != "" {
		// Report it.
		t.Errorf("folders remain: %q, %q", s.mon.store.dir, s.mon.store.stateDir)
	} // end of the check
} // end of TestForgetFolders

// TestUninstallRunsOnlyOnce checks that a second press of the confirm button removes nothing more and lists nothing again.
func TestUninstallRunsOnlyOnce(t *testing.T) {
	// The rig with fake folders and a fake stop.
	r := newSysRig(t, false, false)
	// The first press, with the right word.
	first := post(t, r.h, "/uninstall/confirm", url.Values{"token": {r.token}, "confirm": {uninstallWord}}, fromThisPage)
	// Read the page.
	b1, _ := io.ReadAll(first.Body)
	// The first page lists what was removed.
	if !strings.Contains(string(b1), "removed") {
		// Stop the test.
		t.Fatal("the first press did not list a removal")
	} // end of the first check
	// The second press, as a double click would send it.
	second := post(t, r.h, "/uninstall/confirm", url.Values{"token": {r.token}, "confirm": {uninstallWord}}, fromThisPage)
	// Read the page.
	b2, _ := io.ReadAll(second.Body)
	// It is a normal page.
	if second.StatusCode != http.StatusOK {
		// Report it.
		t.Errorf("second press: status %d", second.StatusCode)
	} // end of the status check
	// It lists fewer removals than the first (the work is not done again).
	if strings.Count(string(b2), "removed") >= strings.Count(string(b1), "removed") {
		// Report it.
		t.Errorf("the second press listed %d removals, the first %d", strings.Count(string(b2), "removed"), strings.Count(string(b1), "removed"))
	} // end of the count check
	// The stop is sent after a short pause; wait until it has come (at most three seconds).
	for i := 0; i < 60 && r.stops.Load() == 0; i++ {
		// A short wait.
		time.Sleep(50 * time.Millisecond)
	} // end of the wait loop
	// Time for a wrong second stop to show up.
	time.Sleep(600 * time.Millisecond)
	// The program is stopped once, however many times the button was pressed.
	if got := r.stops.Load(); got != 1 {
		// Report it.
		t.Errorf("the program was stopped %d times, want 1", got)
	} // end of the stop check
} // end of TestUninstallRunsOnlyOnce
