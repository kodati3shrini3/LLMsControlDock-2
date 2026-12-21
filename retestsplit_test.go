// Package main tells Go that this test belongs to the same program as retest.go.
package main

import ( // import lists the packages this test uses.
	"net/http"          // The status codes.
	"net/http/httptest" // A fake response to read.
	"net/url"           // Building form values.
	"strings"           // Making long texts.
	"testing"           // The test framework.
) // end of the import list

// TestParseRetestForm checks the title and name rules of the re-test form.
func TestParseRetestForm(t *testing.T) {
	// Each case: the form and what must come out.
	cases := []struct {
		// name says what the case is.
		name string
		// form is the submitted form.
		form url.Values
		// title is the title that must come out.
		title string
		// names are the names that must come out.
		names []string
		// code is the status code, 0 for no refusal.
		code int
		// msg is the reason that must be sent.
		msg string
	}{
		{"fine", url.Values{"title": {"  Group A  "}, "model": {"a:1", "b:2"}}, "Group A", []string{"a:1", "b:2"}, 0, ""},
		{"duplicates kept once", url.Values{"model": {"a:1", "a:1", "b:2", "a:1"}}, "", []string{"a:1", "b:2"}, 0, ""},
		{"title too long", url.Values{"title": {strings.Repeat("x", maxRetestTitle+1)}, "model": {"a:1"}}, "", nil, http.StatusBadRequest, "bad title"},
		{"title at the limit", url.Values{"title": {strings.Repeat("x", maxRetestTitle)}, "model": {"a:1"}}, strings.Repeat("x", maxRetestTitle), []string{"a:1"}, 0, ""},
		{"empty name", url.Values{"model": {"a:1", ""}}, "", nil, http.StatusBadRequest, "bad model name"},
		{"name too long", url.Values{"model": {strings.Repeat("m", maxModelNameLen+1)}}, "", nil, http.StatusBadRequest, "bad model name"},
		{"no models", url.Values{"title": {"x"}}, "", nil, http.StatusBadRequest, "bad number of models"},
	}
	// Each case.
	for _, c := range cases {
		// Parse it.
		title, names, code, msg := parseRetestForm(c.form)
		// The four answers must match.
		if title != c.title || strings.Join(names, ",") != strings.Join(c.names, ",") || code != c.code || msg != c.msg {
			// Report it.
			t.Errorf("%s: got %q %v %d %q, want %q %v %d %q", c.name, title, names, code, msg, c.title, c.names, c.code, c.msg)
		} // end of the check
	} // end of the case loop
	// Too many models.
	many := url.Values{}
	// Fill it with one more than allowed.
	for i := 0; i <= maxRetestModels; i++ {
		// A different name each time.
		many.Add("model", "m"+strings.Repeat("x", i%5)+string(rune('a'+i%26))+strings.Repeat("y", i/26))
	} // end of the fill
	// It must be refused.
	if _, _, code, msg := parseRetestForm(many); code != http.StatusBadRequest || msg != "bad number of models" {
		// Report it.
		t.Errorf("too many models: got %d %q", code, msg)
	} // end of the many check
} // end of TestParseRetestForm

// TestTestedNames checks that only the models marked Yes are passed on, in order.
func TestTestedNames(t *testing.T) {
	// Three rows, the middle one not tested.
	rows := []retestRow{{Name: "a", Will: "Yes"}, {Name: "b", Will: "No: loaded"}, {Name: "c", Will: "Yes"}}
	// The names.
	if got := strings.Join(testedNames(rows), ","); got != "a,c" {
		// Report it.
		t.Errorf("got %q, want a,c", got)
	} // end of the check
	// No rows, no names.
	if got := testedNames(nil); len(got) != 0 {
		// Report it.
		t.Errorf("got %v for no rows", got)
	} // end of the empty check
} // end of TestTestedNames

// TestNewRetestJob checks the starting states of a new job.
func TestNewRetestJob(t *testing.T) {
	// One row that will be tested and one that will not.
	rows := []retestRow{{Name: "a", Will: "Yes"}, {Name: "b", Will: "No: not installed"}}
	// The job.
	job := newRetestJob("T", rows)
	// It runs and keeps its title.
	if !job.Running || job.Title != "T" {
		// Report it.
		t.Errorf("job: running %v, title %q", job.Running, job.Title)
	} // end of the job check
	// The first waits.
	if job.Rows[0].State != "waiting" || job.Rows[0].Note != "" {
		// Report it.
		t.Errorf("first row: %q %q", job.Rows[0].State, job.Rows[0].Note)
	} // end of the first check
	// The second is skipped, with the reason and without the "No: " start.
	if job.Rows[1].State != "skipped" || job.Rows[1].Note != "not installed" {
		// Report it.
		t.Errorf("second row: %q %q", job.Rows[1].State, job.Rows[1].Note)
	} // end of the second check
} // end of TestNewRetestJob

// TestRetestBusy checks when a new start must be turned into a look at the running job.
func TestRetestBusy(t *testing.T) {
	// A site with no job.
	s := &retestSite{}
	// Not busy.
	if s.busyLocked() {
		// Report it.
		t.Error("busy without a job")
	} // end of the none check
	// A job that runs.
	s.current = &retestJob{Running: true}
	// Busy.
	if !s.busyLocked() {
		// Report it.
		t.Error("not busy with a running job")
	} // end of the running check
	// A job that has ended.
	s.current = &retestJob{Running: false}
	// Not busy.
	if s.busyLocked() {
		// Report it.
		t.Error("busy with an ended job")
	} // end of the ended check
	// The latest job is the one that was set.
	if s.latest() != s.current {
		// Report it.
		t.Error("latest is not the current job")
	} // end of the latest check
} // end of TestRetestBusy

// TestRetestStopOnlyMarksARunningJob checks that the stop request is remembered for a running job and ignored for an ended one.
func TestRetestStopOnlyMarksARunningJob(t *testing.T) {
	// Two cases: a running job and an ended one.
	for _, running := range []bool{true, false} {
		// A site with that job and a known token.
		s := &retestSite{token: "tok", current: &retestJob{Running: running}}
		// A form from this page, carrying the token.
		r, err := http.NewRequest(http.MethodPost, "/compare/retest/stop", strings.NewReader(url.Values{"token": {"tok"}}.Encode()))
		// The request must build.
		if err != nil {
			// Stop the test.
			t.Fatal(err)
		} // end of the build check
		// The form type and the same-origin mark.
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		// Sent from the monitor's own page.
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		// Collect the answer.
		w := httptest.NewRecorder()
		// Ask for the stop.
		s.stop(w, r)
		// The browser is sent back to the progress page.
		if w.Code != http.StatusSeeOther {
			// Report it.
			t.Errorf("running=%v: status %d, want 303", running, w.Code)
		} // end of the status check
		// The request is remembered only for a running job.
		if s.current.StopAsked != running {
			// Report it.
			t.Errorf("running=%v: StopAsked is %v", running, s.current.StopAsked)
		} // end of the flag check
	} // end of the case loop
} // end of TestRetestStopOnlyMarksARunningJob

// TestRetestSummaryShowsOnlyWhatIsAboveZero checks the summary sentence in the situations the person meets.
func TestRetestSummaryShowsOnlyWhatIsAboveZero(t *testing.T) {
	// The Stop button part, as the person reads it.
	const stopPart = `not started because "Stop after this model" button was pressed`
	// Each case: the row states and the sentence that must come out.
	cases := []struct {
		// name says what the case is.
		name string
		// states are the row states.
		states []string
		// want is the sentence.
		want string
	}{
		{"one done, one running", []string{"done", "testing"}, "1 tested, 1 waiting."},
		{"all done", []string{"done", "done"}, "2 tested."},
		{"one failed", []string{"done", "failed"}, "1 tested, 1 failed."},
		{"one skipped", []string{"done", "skipped"}, "1 tested, 1 skipped."},
		{"waiting and queued count together", []string{"waiting", "testing"}, "2 waiting."},
		{"stop pressed", []string{"done", "stopped", "stopped"}, "1 tested, 2 " + stopPart + "."},
		{"everything at once", []string{"done", "failed", "skipped", "waiting", "stopped"}, "1 tested, 1 failed, 1 skipped, 1 waiting, 1 " + stopPart + "."},
		{"no rows", nil, "0 tested."},
	}
	// Each case.
	for _, c := range cases {
		// A job with those row states.
		job := &retestJob{}
		// Add the rows.
		for _, st := range c.states {
			// One row.
			job.Rows = append(job.Rows, retestRow{State: st})
		} // end of the rows
		// The sentence.
		if got := job.counts(); got != c.want {
			// Report it.
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		} // end of the check
	} // end of the case loop
	// Without the Stop button there is never a word about it.
	if strings.Contains((&retestJob{Rows: []retestRow{{State: "done"}}}).counts(), "Stop") {
		// Report it.
		t.Error("the sentence mentions Stop although nothing was stopped")
	} // end of the no-stop check
} // end of TestRetestSummaryShowsOnlyWhatIsAboveZero

// TestRetestSummaryIsTranslatedPartByPart checks German and French, and that the button name in the sentence is the real button label of that language.
func TestRetestSummaryIsTranslatedPartByPart(t *testing.T) {
	// A page whose job has one of everything that matters.
	page := retestPage{CountParts: []string{"1 tested", "1 waiting", `2 not started because "Stop after this model" button was pressed`}}
	// Each language, with what the sentence must contain.
	for lang, want := range map[string][]string{
		"de": {"1 getestet", "1 wartend", "2 nicht gestartet, weil die Schaltfläche „" + tr("de", "rt.stop_btn") + "“ gedrückt wurde."},
		"fr": {"1 testé(s)", "1 en attente", "2 non démarré(s) car le bouton «\u00a0" + tr("fr", "rt.stop_btn") + "\u00a0» a été pressé."},
	} {
		// The language.
		page.Lang = lang
		// Translate.
		got := page.localCounts()
		// Each wanted piece must be there.
		for _, w := range want {
			// Look for it.
			if !strings.Contains(got, w) {
				// Report it.
				t.Errorf("%s: %q lacks %q", lang, got, w)
			} // end of the check
		} // end of the piece loop
		// No English may be left.
		for _, e := range []string{"tested", "waiting", "not started", "Stop after"} {
			// Look for it.
			if strings.Contains(got, e) {
				// Report it.
				t.Errorf("%s: English %q is left in %q", lang, e, got)
			} // end of the check
		} // end of the English loop
	} // end of the language loop
} // end of TestRetestSummaryIsTranslatedPartByPart

// TestStoppedRowNamesTheButton checks that the progress-table label names the Stop button exactly as the button is written, in every language.
func TestStoppedRowNamesTheButton(t *testing.T) {
	// Each language.
	for _, lang := range []string{"en", "de", "fr"} {
		// The label and the button text.
		label, button := tr(lang, "rt.st_stopped"), tr(lang, "rt.stop_btn")
		// The label must contain the button text, so the two can be matched by eye.
		if !strings.Contains(label, button) {
			// Report it.
			t.Errorf("%s: label %q does not name the button %q", lang, label, button)
		} // end of the check
	} // end of the language loop
} // end of TestStoppedRowNamesTheButton
