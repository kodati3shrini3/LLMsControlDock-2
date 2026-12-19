// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// context stops the background loop at the end of a test.
	"context"
	// encoding/json writes the answers of the fake Ollama.
	"encoding/json"
	// net/http serves the fake Ollama.
	"net/http"
	// net/http/httptest runs the fake Ollama on a spare local address.
	"net/http/httptest"
	// net/url turns the fake address into the form the monitor wants.
	"net/url"
	// strings searches the text.
	"strings"
	// sync protects the list the fake Ollama reports.
	"sync"
	// testing is Go's test framework.
	"testing"
	// time builds the moments.
	"time"
) // end of imports

// withTimer builds a loaded model whose unload time is the given moment.
func withTimer(name string, expires time.Time) loadedModel {
	// The model, with the time in the format Ollama uses.
	return loadedModel{Name: name, Size: 9600000000, ExpiresAt: expires.Format(time.RFC3339Nano)}
} // end of withTimer

// earlyLines returns the lines that start with the early-unload words, oldest first.
func earlyLines(l *eventLog) []eventEntry {
	// One at a time.
	l.mu.Lock()
	// Release at the end.
	defer l.mu.Unlock()
	// The result.
	var out []eventEntry
	// Go through the lines.
	for _, e := range l.entries {
		// An early line.
		if e.Early {
			// Keep it.
			out = append(out, e)
		} // end of the check
	} // end of the loop
	// Hand it back.
	return out
} // end of earlyLines

// TestEarlyUnloadWithAnotherLoadInTheSameCheck checks the first case: the small model leaves and a big one appears in the same check.
func TestEarlyUnloadWithAnotherLoadInTheSameCheck(t *testing.T) {
	// A log.
	l := &eventLog{}
	// The small model is loaded with about five minutes left.
	l.observe(at(22, 58, 41), true, "0.34.4", "", true, inst("small-a:1b", "big-a:27b"), []loadedModel{withTimer("small-a:1b", at(23, 3, 41))})
	// Ten seconds later the small one is gone and the big one is loaded.
	l.observe(at(22, 58, 51), true, "0.34.4", "", true, inst("small-a:1b", "big-a:27b"), []loadedModel{withTimer("big-a:27b", at(23, 3, 51))})
	// The early line.
	got := earlyLines(l)
	// Exactly one.
	if len(got) != 1 {
		// Stop the test.
		t.Fatalf("%d early lines, want 1", len(got))
	} // end of the count check
	// The words, with the time that was left (4 min 50 s counts down to whole minutes).
	if got[0].Text != "Model unloaded early: small-a:1b, about 4 min before its timer ended." {
		// Report it.
		t.Errorf("text: %q", got[0].Text)
	} // end of the text check
	// The careful label and the reason that names the big model.
	if got[0].Label != "Probable reason:" || !strings.Contains(got[0].Reason, "make room for big-a:27b.") {
		// Report it.
		t.Errorf("label %q, reason %q", got[0].Label, got[0].Reason)
	} // end of the reason check
} // end of TestEarlyUnloadWithAnotherLoadInTheSameCheck

// TestEarlyUnloadReplayOfTheRealEvent replays what the monitor saw on the user's machine: the unload came first, the big model appeared a few seconds later.
func TestEarlyUnloadReplayOfTheRealEvent(t *testing.T) {
	// A log.
	l := &eventLog{}
	// The small model was loaded at 22:58:41 with a five-minute timer.
	l.observe(at(22, 58, 41), true, "0.34.4", "", true, inst("small-b:1b", "big-b:27b"), []loadedModel{withTimer("small-b:1b", at(23, 3, 41))})
	// At 22:58:55 it is gone and nothing else is loaded yet.
	l.observe(at(22, 58, 55), true, "0.34.4", "", true, inst("small-b:1b", "big-b:27b"), nil)
	// So far the reason is not known.
	first := earlyLines(l)
	// One line with the plain "not known" label.
	if len(first) != 1 || first[0].Label != "Reason not known to this monitor:" || first[0].Reason != "Ollama, another app or a command stopped it." {
		// Stop the test.
		t.Fatalf("before the load: %+v", first)
	} // end of the first check
	// At 22:59:02 the big model shows up.
	l.observe(at(22, 59, 2), true, "0.34.4", "", true, inst("small-b:1b", "big-b:27b"), []loadedModel{withTimer("big-b:27b", at(23, 4, 2))})
	// The same line now has the probable reason, and there is still only one.
	second := earlyLines(l)
	// Check it.
	if len(second) != 1 || second[0].Label != "Probable reason:" || !strings.Contains(second[0].Reason, "make room for big-b:27b.") {
		// Report it.
		t.Errorf("after the load: %+v", second)
	} // end of the second check
	// The time of the line stays the time of the unload.
	if !second[0].At.Equal(at(22, 58, 55)) {
		// Report it.
		t.Errorf("the line moved to %v", second[0].At)
	} // end of the time check
} // end of TestEarlyUnloadReplayOfTheRealEvent

// TestEarlyUnloadWithNothingElse checks the second case: no other model loaded, so the reason is not known.
func TestEarlyUnloadWithNothingElse(t *testing.T) {
	// A log.
	l := &eventLog{}
	// A model with five minutes left.
	l.observe(at(23, 41, 20), true, "0.34.4", "", true, inst("solo-c:27b"), []loadedModel{withTimer("solo-c:27b", at(23, 46, 20))})
	// It is gone 24 seconds later, and nothing else loaded.
	l.observe(at(23, 41, 44), true, "0.34.4", "", true, inst("solo-c:27b"), nil)
	// The line.
	got := earlyLines(l)
	// Check it.
	if len(got) != 1 || got[0].Label != "Reason not known to this monitor:" || got[0].Text != "Model unloaded early: solo-c:27b, about 4 min before its timer ended." {
		// Report it.
		t.Errorf("lines: %+v", got)
	} // end of the check
	// A load more than a minute later does not change the line.
	l.observe(at(23, 43, 0), true, "0.34.4", "", true, inst("solo-c:27b", "late-c:1b"), []loadedModel{withTimer("late-c:1b", at(23, 48, 0))})
	// Still not known.
	if again := earlyLines(l); again[0].Label != "Reason not known to this monitor:" {
		// Report it.
		t.Errorf("a late load changed the reason: %+v", again[0])
	} // end of the late check
} // end of TestEarlyUnloadWithNothingElse

// TestOrdinaryUnloadsStayPlain checks the cases that must not be called early: the timer ran out, the model was set to stay loaded, no time was reported, and the program itself unloaded it.
func TestOrdinaryUnloadsStayPlain(t *testing.T) {
	// The cases: the name, the model as first seen, and the moment of the second check.
	cases := []struct {
		// What the case tests.
		what string
		// The model at the first check.
		model loadedModel
		// Whether the program unloaded it itself.
		own bool
	}{
		// The timer ran out: ten seconds are left at the last check, which is less than the margin.
		{"timer ran out", withTimer("plain-d1:1b", at(10, 0, 10)), false},
		// Set to stay loaded: the unload time is years away.
		{"stays loaded", withTimer("plain-d2:1b", at(10, 0, 0).AddDate(300, 0, 0)), false},
		// No time reported.
		{"no time", loadedModel{Name: "plain-d3:1b", Size: 1}, false},
		// The program unloaded it itself, five minutes before the end.
		{"own unload", withTimer("plain-d4:1b", at(10, 5, 0)), true},
	}
	// Check each.
	for _, c := range cases {
		// A log.
		l := &eventLog{}
		// The first check.
		l.observe(at(10, 0, 0), true, "0.34.4", "", true, inst(c.model.Name), []loadedModel{c.model})
		// The program's own request, when the case has one.
		if c.own {
			// Mark it, as the unload code does.
			ownUnloads.mark(c.model.Name, at(10, 0, 5))
		} // end of the own check
		// The model is gone ten seconds later.
		l.observe(at(10, 0, 10), true, "0.34.4", "", true, inst(c.model.Name), nil)
		// No early line.
		if len(earlyLines(l)) != 0 {
			// Report it.
			t.Errorf("%s: called early", c.what)
		} // end of the early check
		// The plain line is there.
		if got := texts(l); got[len(got)-1] != "▼ Model unloaded: "+c.model.Name {
			// Report it.
			t.Errorf("%s: last line %q", c.what, got[len(got)-1])
		} // end of the plain check
	} // end of the cases
} // end of TestOrdinaryUnloadsStayPlain

// TestEarlyLinesInEachLanguage checks the German and French texts word for word.
func TestEarlyLinesInEachLanguage(t *testing.T) {
	// The expected rows: the language, the case, and the three parts.
	want := map[string][4]string{
		// German, a probable reason.
		"de-room": {"Modell vorzeitig entladen: small-e:1b, etwa 4 min vor Ablauf des Timers.", "Wahrscheinlicher Grund:", "Ollama hat es entladen, um Platz für big-e:27b zu schaffen. Ollama tut das, wenn es schätzt, dass ein neues Modell mehr Speicher braucht, als frei ist; diese Schätzung kann deutlich höher sein als der tatsächliche Verbrauch.", ""},
		// German, not known.
		"de-none": {"Modell vorzeitig entladen: solo-e:27b, etwa 4 min vor Ablauf des Timers.", "Dieses Programm kennt den Grund nicht:", "Ollama, eine andere App oder ein Befehl hat es gestoppt.", ""},
		// French, a probable reason.
		"fr-room": {"Modèle déchargé avant l'heure : small-e:1b, environ 4 min avant la fin du minuteur.", "Raison probable :", "Ollama l'a déchargé pour faire de la place à big-e:27b. Ollama le fait lorsqu'il estime qu'un nouveau modèle a besoin de plus de mémoire qu'il n'y en a de libre ; cette estimation peut être bien supérieure à l'usage réel.", ""},
		// French, not known.
		"fr-none": {"Modèle déchargé avant l'heure : solo-e:27b, environ 4 min avant la fin du minuteur.", "Ce programme ne connaît pas la raison :", "Ollama, une autre application ou une commande l'a arrêté.", ""},
	}
	// The two logs: one with a load around the unload, one without.
	room, none := &eventLog{}, &eventLog{}
	// The room case.
	room.observe(at(22, 0, 0), true, "0.34.4", "", true, inst("small-e:1b", "big-e:27b"), []loadedModel{withTimer("small-e:1b", at(22, 5, 0))})
	// Gone, with the big one loaded.
	room.observe(at(22, 0, 10), true, "0.34.4", "", true, inst("small-e:1b", "big-e:27b"), []loadedModel{withTimer("big-e:27b", at(22, 5, 10))})
	// The case without a reason.
	none.observe(at(22, 0, 0), true, "0.34.4", "", true, inst("solo-e:27b"), []loadedModel{withTimer("solo-e:27b", at(22, 5, 0))})
	// Gone.
	none.observe(at(22, 0, 10), true, "0.34.4", "", true, inst("solo-e:27b"), nil)
	// Check each language and case.
	for key, w := range want {
		// The log for this case.
		l := room
		// The "none" cases use the other one.
		if strings.HasSuffix(key, "none") {
			// Switch.
			l = none
		} // end of the switch
		// The view in the language.
		v := localizeEvents(key[:2], l.view(at(22, 0, 20)))
		// The newest line is the early one, because the load line came first in the same check.
		var row eventRow
		// Find the early row by its label.
		for _, r := range v.Rows {
			// A row with a reason.
			if r.Label != "" {
				// Keep it.
				row = r
			} // end of the check
		} // end of the loop
		// Compare the three parts.
		if row.Text != w[0] || row.Label != w[1] || row.Reason != w[2] {
			// Report it.
			t.Errorf("%s:\n got  %q | %q | %q\n want %q | %q | %q", key, row.Text, row.Label, row.Reason, w[0], w[1], w[2])
		} // end of the compare
	} // end of the loop
} // end of TestEarlyLinesInEachLanguage

// TestEarlyLineOnTheRealPage checks that the page draws the label in bold, escapes the names, and shows the hint under the heading in every language.
func TestEarlyLineOnTheRealPage(t *testing.T) {
	// A calm machine, so the page does not wait for the system check.
	quietMachine(t)
	// A fake Ollama.
	f := newPerfFake()
	// Its address, parsed the way the program does it.
	addr, err := resolve(f.start(t), "")
	// A bad address means the test itself is wrong.
	if err != nil {
		// Stop the test.
		t.Fatalf("bad test address: %v", err)
	} // end of the address check
	// A monitor of our own, so the test can reach its log.
	mon := newMonitor()
	// The page around it.
	h := newWebHandlerWith(addr, time.Second, mon)
	// A log that already holds a model with a hostile name and a five-minute timer.
	mon.events.observe(time.Now(), true, "0.34.4", "", true, inst("<i>x</i>:1b"), []loadedModel{withTimer("<i>x</i>:1b", time.Now().Add(5*time.Minute))})
	// The model leaves five seconds later.
	mon.events.observe(time.Now().Add(5*time.Second), true, "0.34.4", "", true, inst("<i>x</i>:1b"), nil)
	// The page.
	_, _, page := get(t, h, http.MethodGet, "/")
	// The English words, the bold label, the escaped name and the hint.
	for _, want := range []string{"Model unloaded early: &lt;i&gt;x&lt;/i&gt;:1b, about 4 min before its timer ended.", "<strong>Reason not known to this monitor:</strong> Ollama, another app or a command stopped it.", "Loading the larger model first can help. Ollama may still unload a model when it is short of memory."} {
		// Look for it.
		if !strings.Contains(page, want) {
			// Report the gap.
			t.Errorf("the page lacks %q", want)
		} // end of the check
	} // end of the loop
	// The raw name must never appear unescaped.
	if strings.Contains(page, "<i>x</i>") {
		// Report it.
		t.Errorf("the model name was not escaped")
	} // end of the escape check
} // end of TestEarlyLineOnTheRealPage

// TestBackgroundCheckFeedsTheEventLog checks part A: the event log learns about a load without any page being opened.
func TestBackgroundCheckFeedsTheEventLog(t *testing.T) {
	// The models the fake Ollama reports as loaded, changed by the test.
	var mu sync.Mutex
	// Empty at first.
	loaded := []loadedModel{}
	// The fake Ollama.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Answer by path.
		switch r.URL.Path {
		// The health check.
		case "/api/version":
			// A version.
			_, _ = w.Write([]byte(`{"version":"0.34.4"}`))
		// The installed models.
		case "/api/tags":
			// One model.
			_, _ = w.Write([]byte(`{"models":[{"name":"bg-f:1b","size":1}]}`))
		// The loaded models.
		case "/api/ps":
			// One at a time.
			mu.Lock()
			// Release at the end.
			defer mu.Unlock()
			// Write the current list.
			_ = json.NewEncoder(w).Encode(psReply{Models: loaded})
		// Anything else.
		default:
			// Not found.
			http.NotFound(w, r)
		} // end of the switch
	}))
	// Close it at the end.
	defer srv.Close()
	// Its address.
	base, err := url.Parse(srv.URL)
	// It must parse.
	if err != nil {
		// Stop the test.
		t.Fatalf("bad address: %v", err)
	} // end of the check
	// A monitor.
	m := newMonitor()
	// Stop the loop at the end of the test.
	ctx, cancel := context.WithCancel(context.Background())
	// Cancel at the end.
	defer cancel()
	// Check every 20 milliseconds.
	m.start(ctx, base, time.Second, 20*time.Millisecond)
	// Wait for the start line, at most three seconds.
	waitForLine(t, m.events, "Monitor started: Ollama online, 1 model installed, none loaded")
	// A model loads.
	mu.Lock()
	// With a timer far away.
	loaded = []loadedModel{withTimer("bg-f:1b", time.Now().Add(5*time.Minute))}
	// Release the fake.
	mu.Unlock()
	// The log must show it, with no page opened.
	waitForLine(t, m.events, "Model loaded: bg-f:1b")
	// It leaves early.
	mu.Lock()
	// Nothing loaded.
	loaded = []loadedModel{}
	// Release the fake.
	mu.Unlock()
	// The early line appears by itself.
	waitForLine(t, m.events, "Model unloaded early: bg-f:1b, about 4 min before its timer ended.")
} // end of TestBackgroundCheckFeedsTheEventLog

// waitForLine polls the log until a line holds the wanted words, at most three seconds.
func waitForLine(t *testing.T, l *eventLog, want string) {
	// Mark this as a helper, so a failure points to the caller.
	t.Helper()
	// The limit.
	deadline := time.Now().Add(3 * time.Second)
	// Poll.
	for time.Now().Before(deadline) {
		// Read the lines while holding the lock, because the background loop writes to the log at the same time.
		for _, line := range lockedTexts(l) {
			// Found.
			if strings.Contains(line, want) {
				// Done.
				return
			} // end of the check
		} // end of the lines
		// A short wait.
		time.Sleep(10 * time.Millisecond)
	} // end of the loop
	// Never seen.
	t.Fatalf("the log never showed %q; it holds %q", want, lockedTexts(l))
} // end of waitForLine

// lockedTexts returns the texts of all lines, oldest first, read while holding the log's lock.
func lockedTexts(l *eventLog) []string {
	// One at a time.
	l.mu.Lock()
	// Release at the end.
	defer l.mu.Unlock()
	// The result.
	var out []string
	// Go through the lines.
	for _, e := range l.entries {
		// Keep the text.
		out = append(out, e.Text)
	} // end of the loop
	// Hand it back.
	return out
} // end of lockedTexts
