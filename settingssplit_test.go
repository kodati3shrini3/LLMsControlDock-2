// Package main tells Go that this test belongs to the same program as settingspage.go.
package main

import ( // import lists the packages this test uses.
	"net/http"      // Status codes.
	"net/url"       // The form values.
	"os"            // Making a file that blocks a folder.
	"path/filepath" // Building the blocked path.
	"strconv"       // Writing the default numbers as text.
	"strings"       // Searching the messages.
	"testing"       // The test framework.
) // end of the import list

// TestSavedWord checks that only the two known words reach the page.
func TestSavedWord(t *testing.T) {
	// Each word and what must come out.
	for in, want := range map[string]string{"saved": "saved", "reset": "reset", "": "", "draft": "", "<script>": "", "Saved": ""} {
		// Ask.
		if got := savedWord(in); got != want {
			// Report it.
			t.Errorf("savedWord(%q) = %q, want %q", in, got, want)
		} // end of the check
	} // end of the loop
} // end of TestSavedWord

// TestCleanPath checks that an empty folder stays empty and others are cleaned.
func TestCleanPath(t *testing.T) {
	// Empty stays empty (filepath.Clean would make it a dot).
	if got := cleanPath(""); got != "" {
		// Report it.
		t.Errorf("empty became %q", got)
	} // end of the empty check
	// A messy path is cleaned.
	if got := cleanPath("/a/b/../c//d/"); got != "/a/c/d" {
		// Report it.
		t.Errorf("got %q", got)
	} // end of the clean check
} // end of TestCleanPath

// TestTypedFromForm checks the trimming and the yes/no switch.
func TestTypedFromForm(t *testing.T) {
	// The form fields.
	fields := map[string]string{"ollama_url": "  http://x:1  ", "interval": " 12 ", "timeout": "4\t", "history": "\n45", "savehistory": "yes"}
	// Read them.
	got := typedFromForm(func(k string) string { return fields[k] })
	// The trimmed texts and the switch.
	if got.Address != "http://x:1" || got.Interval != "12" || got.Timeout != "4" || got.History != "45" || got.SaveHistory != "yes" {
		// Report it.
		t.Errorf("got %+v", got)
	} // end of the check
	// Anything but yes is no, including a different capital.
	for _, v := range []string{"", "no", "Yes", "true", "on"} {
		// Read it.
		if g := typedFromForm(func(k string) string { return map[string]string{"savehistory": v}[k] }); g.SaveHistory != "no" {
			// Report it.
			t.Errorf("savehistory %q gave %q, want no", v, g.SaveHistory)
		} // end of the check
	} // end of the loop
} // end of TestTypedFromForm

// TestSettingsFromTyped checks the numbers, the "equal to the default is not set" rule and the problems.
func TestSettingsFromTyped(t *testing.T) {
	// The default numbers as text.
	di, dt, dh := strconv.Itoa(int(sampleEvery.Seconds())), strconv.Itoa(int(defaultCheckTimeout.Seconds())), strconv.Itoa(int(chartWindow.Minutes()))
	// Values equal to the defaults are stored as not set, and the default address too.
	next, problems := settingsFromTyped(settingsFormValues{Address: defaultOllamaURL, Interval: di, Timeout: dt, History: dh, SaveHistory: "no"})
	// Nothing is set and nothing is wrong.
	if next != (appSettings{}) || len(problems) != 0 {
		// Report it.
		t.Errorf("defaults: %+v %v", next, problems)
	} // end of the defaults check
	// Empty texts mean not set.
	if next, problems := settingsFromTyped(settingsFormValues{SaveHistory: "no"}); next != (appSettings{}) || len(problems) != 0 {
		// Report it.
		t.Errorf("empty: %+v %v", next, problems)
	} // end of the empty check
	// Real values are kept.
	next, problems = settingsFromTyped(settingsFormValues{Address: "http://198.51.100.5:11434", Interval: "12", Timeout: "4", History: "45", SaveHistory: "yes"})
	// All five.
	if next.OllamaURL != "http://198.51.100.5:11434" || next.IntervalSeconds != 12 || next.TimeoutSeconds != 4 || next.HistoryMinutes != 45 || !next.SaveHistory || len(problems) != 0 {
		// Report it.
		t.Errorf("values: %+v %v", next, problems)
	} // end of the values check
	// A word instead of a number is named, and the other numbers are still read.
	next, problems = settingsFromTyped(settingsFormValues{Interval: "abc", Timeout: "4", History: "45", SaveHistory: "no"})
	// The message and the other values.
	if len(problems) != 1 || problems[0] != "Check interval: use a whole number." || next.TimeoutSeconds != 4 || next.HistoryMinutes != 45 {
		// Report it.
		t.Errorf("word: %+v %v", next, problems)
	} // end of the word check
	// Each number is named by its own name.
	_, problems = settingsFromTyped(settingsFormValues{Interval: "1.5", Timeout: "x", History: "y"})
	// Three messages.
	if got := strings.Join(problems, "|"); got != "Check interval: use a whole number.|Check timeout: use a whole number.|Chart history: use a whole number." {
		// Report it.
		t.Errorf("names: %q", got)
	} // end of the names check
	// A value outside the limits is reported by the limit check.
	if _, problems := settingsFromTyped(settingsFormValues{Interval: "999", SaveHistory: "no"}); len(problems) != 1 || !strings.Contains(problems[0], "Check interval") {
		// Report it.
		t.Errorf("limit: %v", problems)
	} // end of the limit check
} // end of TestSettingsFromTyped

// TestOverlapProblem checks the timeout against the interval, with either at its default.
func TestOverlapProblem(t *testing.T) {
	// The defaults in seconds.
	di, dt := int(sampleEvery.Seconds()), int(defaultCheckTimeout.Seconds())
	// Each case: the settings and whether a problem is expected.
	cases := []struct {
		// name says what the case is.
		name string
		// a is the new settings.
		a appSettings
		// bad is true when a problem is expected.
		bad bool
	}{
		{"defaults", appSettings{}, false},
		{"timeout shorter", appSettings{IntervalSeconds: 10, TimeoutSeconds: 9}, false},
		{"timeout equal", appSettings{IntervalSeconds: 10, TimeoutSeconds: 10}, true},
		{"timeout longer", appSettings{IntervalSeconds: 10, TimeoutSeconds: 20}, true},
		{"timeout above the default interval", appSettings{TimeoutSeconds: di + 1}, true},
		{"interval below the default timeout", appSettings{IntervalSeconds: dt}, true},
	}
	// Each case.
	for _, c := range cases {
		// Ask.
		msg := overlapProblem(c.a)
		// The answer must match.
		if (msg != "") != c.bad || (c.bad && !strings.Contains(msg, "shorter than the check interval")) {
			// Report it.
			t.Errorf("%s: got %q, want a problem: %v", c.name, msg, c.bad)
		} // end of the check
	} // end of the loop
} // end of TestOverlapProblem

// TestSettingsSaveFailureIsShown checks that a settings file that cannot be written gives an error page, and that nothing is shown as saved.
func TestSettingsSaveFailureIsShown(t *testing.T) {
	// The rig with a store in a temporary folder.
	rig := newSettingsRig(t, runInfo{Listen: "127.0.0.1:8765", ListenSource: sourceDefault})
	// A plain file, so that nothing can be written below it.
	blocker := filepath.Join(t.TempDir(), "file")
	// Create it.
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		// Stop the test.
		t.Fatal(err)
	} // end of the file check
	// Point the store at the blocked place.
	rig.mon.store.dir = filepath.Join(blocker, "sub")
	// Save real values.
	res := rig.save(t, url.Values{"interval": {"12"}, "timeout": {"4"}, "history": {"45"}})
	// The page.
	body := bodyOf(res)
	// An error status, with the reason, and no redirect to the saved note.
	if res.StatusCode != http.StatusInternalServerError || !strings.Contains(body, "The settings could not be saved") || res.Header.Get("Location") != "" {
		// Report it.
		t.Errorf("status %d, location %q, body %.200s", res.StatusCode, res.Header.Get("Location"), body)
	} // end of the check
} // end of TestSettingsSaveFailureIsShown

// TestSettingsFormIsLimited checks that a form bigger than the limit is refused and changes nothing.
func TestSettingsFormIsLimited(t *testing.T) {
	// The rig.
	rig := newSettingsRig(t, runInfo{Listen: "127.0.0.1:8765", ListenSource: sourceDefault})
	// A form far above 4096 bytes.
	res := rig.save(t, url.Values{"ollama_url": {strings.Repeat("a", 6000)}})
	// It is refused as a bad form.
	if res.StatusCode != http.StatusBadRequest {
		// Report it.
		t.Errorf("status %d, want 400", res.StatusCode)
	} // end of the status check
	// Nothing was saved.
	if rig.mon.store.get() != (appSettings{}) {
		// Report it.
		t.Errorf("settings changed: %+v", rig.mon.store.get())
	} // end of the unchanged check
	// A form just under the limit is read.
	if res := rig.save(t, url.Values{"ollama_url": {"http://198.51.100.5:11434"}, "interval": {"12"}, "timeout": {"4"}, "history": {"45"}}); res.StatusCode != http.StatusSeeOther {
		// Report it.
		t.Errorf("a normal form gave status %d", res.StatusCode)
	} // end of the normal check
} // end of TestSettingsFormIsLimited
