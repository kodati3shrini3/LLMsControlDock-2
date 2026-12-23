// Package main tells Go that this folder builds into a runnable program.
package main

import ( // The standard-library packages these tests use.
	"net/http"          // Builds the fake Ollama and the requests.
	"net/http/httptest" // Records the pages without a real network.
	"net/url"           // Holds the fake Ollama address.
	"path/filepath"     // Builds paths in the temporary folder.
	"strings"           // Searches the pages.
	"testing"           // The test framework.
	"time"              // Fixed moments for the scenarios.
) // End of imports.

// stateFixture makes a tracker in a throw-away folder.
func stateFixture(t *testing.T) (*deletedStore, *modelTracker) {
	t.Helper()                                                               // Report failures at the caller.
	deleted := openDeletedStore(filepath.Join(t.TempDir(), deletedFileName)) // Never the real list.
	return deleted, newModelTracker(deleted)                                 // The pair.
} // End of stateFixture.

// TestModelStateScenarios walks through delete, restore, changed copy and removal outside the program.
func TestModelStateScenarios(t *testing.T) {
	deleted, tr := stateFixture(t)                                    // Fresh stores.
	run := okRun("a:4b", 100)                                         // A test saved without a digest, like today's.
	when := run.Time.Add(time.Hour)                                   // Deleted after the test.
	here := []installedModel{{Name: "a:4b", Digest: "one"}}           // Installed, first copy.
	other := []installedModel{{Name: "a:4b", Digest: "two"}}          // Installed, different copy.
	none := []installedModel{}                                        // Not installed.
	check := func(label string, list []installedModel, want string) { // One step of the story.
		t.Helper()                                                      // Report at the caller.
		tr.observe(list, []string{"a:4b"})                              // Note what is there.
		got := tr.state(run, list).line("en")                           // The text under the name.
		if (want == "" && got != "") || !strings.HasPrefix(got, want) { // Compare.
			t.Errorf("%s: got %q, want %q", label, got, want) // Report.
		} // End of the check.
	} // End of check.
	check("installed", here, "")                                                                    // Nothing to say.
	if err := deleted.add(deletedModel{Name: "a:4b", Digest: "one", DeletedAt: when}); err != nil { // Delete through the program.
		t.Fatal(err) // Stop.
	} // End of the add.
	want := "(deleted on " + when.UTC().Format(stateTimeLayout) + ")"                                   // The expected line.
	check("deleted", none, want)                                                                        // Shown with its date.
	check("same copy back", here, "")                                                                   // Reinstated.
	check("removed outside after a restore", none, "(deleted, date unknown; first noticed missing on ") // Old date not reused.
	check("different copy back", other, "(older copy, re-test)")                                        // Flagged.
	run.Digest = "two"                                                                                  // Re-tested: the digest is now saved.
	check("after re-test", other, "")                                                                   // Normal again.
	check("updated by a pull", here, "(older copy, re-test)")                                           // A changed copy is flagged even without a deletion.
	reopened := newModelTracker(deleted)                                                                // The program restarts.
	if len(reopened.seen) == 0 {                                                                        // Observations must survive.
		t.Error("observations were not saved") // Report.
	} // End of the check.
} // End of TestModelStateScenarios.

// TestModelStateWithoutRecord covers a model removed outside the program, or forgotten on the home page.
func TestModelStateWithoutRecord(t *testing.T) {
	_, tr := stateFixture(t)                                            // No deletion record.
	run := okRun("b:4b", 100)                                           // A saved test.
	tr.observe(nil, []string{"b:4b"})                                   // Seen missing.
	got := tr.state(run, nil)                                           // Its state.
	if !got.Gone || !got.DeletedAt.IsZero() || got.NoticedAt.IsZero() { // Unknown date, noticed time kept.
		t.Errorf("state %+v", got) // Report.
	} // End of the check.
	var missing *modelTracker                                                          // No tracker at all.
	if line := missing.state(run, nil).line("en"); line != "(deleted, date unknown)" { // Still marked.
		t.Errorf("line %q", line) // Report.
	} // End of the check.
} // End of TestModelStateWithoutRecord.

// TestDeletedModelIsNotRanked makes sure a deleted model neither wins nor sets the standard for the others.
func TestDeletedModelIsNotRanked(t *testing.T) {
	installed := map[string]modelDetails{"a:4b": {}, "b:4b": {}}                             // The fast one is gone.
	gone := okRun("gone:4b", 900)                                                            // The fastest.
	gone.Time, gone.OllamaVersion = cmpBase.Add(1000*time.Hour), "9.9.9"                     // Newer and different, which must not matter.
	g := groupRuns([]perfRun{gone, okRun("a:4b", 100), okRun("b:4b", 200)}, installed, true) // One group.
	for _, m := range g[0].Models {                                                          // Every model.
		if (m.Name == "gone:4b") != (m.Rank == 0) { // Only the deleted one is unranked.
			t.Errorf("%s rank %d, reasons %v", m.Name, m.Rank, m.Reasons) // Report.
		} // End of the check.
	} // End of the loop.
} // End of TestDeletedModelIsNotRanked.

// TestComparePageAndDownloadsMarkDeleted checks the page in three languages, the CSV and the PDF.
func TestComparePageAndDownloadsMarkDeleted(t *testing.T) {
	srv := fakeOllama(t, func(w http.ResponseWriter, r *http.Request) { // An Ollama with no models.
		w.Write([]byte(`{"models":[]}`)) // Empty list.
	}) // End of the fake.
	base, _ := url.Parse(srv.URL)                                                                                   // Its address.
	addr := ollamaAddress{URL: base}                                                                                // The program's form of it.
	store := openPerfStore(filepath.Join(t.TempDir(), "performance.json"), "")                                      // Throw-away results.
	deleted, tr := stateFixture(t)                                                                                  // Throw-away list.
	store.tracker = tr                                                                                              // Join them.
	run := okRun("a:4b", 100)                                                                                       // A saved test.
	store.add(run)                                                                                                  // Keep it.
	deleted.add(deletedModel{Name: "a:4b", DeletedAt: run.Time.Add(time.Hour)})                                     // Then deleted.
	token := strings.Repeat("a", 32)                                                                                // A page token.
	for lang, want := range map[string]string{"en": "(deleted on ", "de": "(gelöscht am ", "fr": "(supprimé le "} { // Each language.
		req := httptest.NewRequest(http.MethodPost, "/compare", strings.NewReader("token="+token)) // The page's own form.
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")                        // Form type.
		req.Header.Set("Sec-Fetch-Site", "same-origin")                                            // Same page.
		req.AddCookie(&http.Cookie{Name: langCookieName, Value: lang})                             // The language.
		rec := httptest.NewRecorder()                                                              // Record.
		compareHandler(addr, token, store)(rec, req)                                               // Draw.
		body := rec.Body.String()                                                                  // The page.
		if !strings.Contains(body, "<s>a:4b</s>") || !strings.Contains(body, want) {               // Struck name and date.
			t.Errorf("%s page lacks the marking (status %d)", lang, rec.Code) // Report.
		} // End of the check.
	} // End of the languages.
	req := httptest.NewRequest(http.MethodPost, "/compare", nil)                                   // For building the data.
	data := gatherCompare(req, addr, store)                                                        // The downloads use this.
	csv := string(writeCompareCSV(data, cmpBase))                                                  // The CSV.
	if !strings.Contains(csv, ",deleted,"+run.Time.Add(time.Hour).UTC().Format(stateTimeLayout)) { // Status and date.
		t.Error("CSV lacks status and date") // Report.
	} // End of the check.
	pdf := writeComparePDF(data, cmpBase)         // The PDF.
	pdfCheck(t, pdf)                              // Still valid.
	if !strings.Contains(string(pdf), "0.8 w ") { // The strike stroke.
		t.Error("PDF has no strike-through stroke") // Report.
	} // End of the check.
} // End of TestComparePageAndDownloadsMarkDeleted.

// TestEstimatedClassLabelIsTranslated checks the size label of a model whose class was estimated, on the German and French pages.
func TestEstimatedClassLabelIsTranslated(t *testing.T) {
	for lang, want := range map[string]string{ // The expected wording in each language.
		"en": "not reported (class estimated from memory use)",              // English stays as built.
		"de": "nicht gemeldet (Klasse aus dem Speicherverbrauch geschätzt)", // German.
		"fr": "non communiqué (classe estimée d'après la mémoire utilisée)", // French.
	} { // Each language.
		if got := localizeCmpCell(lang, "not reported (class estimated from memory use)"); got != want { // The model with no size.
			t.Errorf("%s: %q", lang, got) // Report.
		} // End of the check.
	} // End of the loop.
	if got := localizeCmpCell("de", "7.3B (class estimated from memory use)"); !strings.HasPrefix(got, "7.3B (Klasse ") { // A model with a size keeps its figure.
		t.Errorf("sized label: %q", got) // Report.
	} // End of the check.
} // End of TestEstimatedClassLabelIsTranslated.
