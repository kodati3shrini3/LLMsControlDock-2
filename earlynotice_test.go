// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// net/http provides the method names and the cookie type.
	"net/http"
	// net/http/httptest records the replies.
	"net/http/httptest"
	// net/url builds the form values.
	"net/url"
	// regexp reads the event number out of the page.
	"regexp"
	// strings searches the page text.
	"strings"
	// testing is Go's test framework.
	"testing"
	// time builds the moments.
	"time"
) // end of imports

// noticePanel is the opening of the notice as the template writes it; the stylesheet has the class name too, but the page does not.
const noticePanel = `class="panel earlynotice"`

// noticeRig builds a page around a monitor of the test's own, so the test can put events straight into its log.
func noticeRig(t *testing.T) (http.Handler, *monitor, string) {
	// Mark this as a helper.
	t.Helper()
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
	// A monitor of our own.
	mon := newMonitor()
	// The page around it.
	h := newWebHandlerWith(addr, time.Second, mon)
	// The first page also writes the start line and carries the token.
	_, _, body := get(t, h, http.MethodGet, "/")
	// Find the token.
	m := regexp.MustCompile(`name="token" value="([0-9a-f]{32})"`).FindStringSubmatch(body)
	// The page must carry one.
	if m == nil {
		// Stop the test.
		t.Fatalf("no token in the page")
	} // end of the token check
	// Hand everything back.
	return h, mon, m[1]
} // end of noticeRig

// earlyEvent puts an early unload of the named model into the log, written at the given moment, with 4 min 50 s of its timer left.
func earlyEvent(mon *monitor, name string, at time.Time) {
	// The model is loaded, and its timer ends 4 min 50 s after the moment it disappears.
	mon.events.observe(at.Add(-5*time.Second), true, "0.34.4", "", true, inst(name), []loadedModel{withTimer(name, at.Add(4*time.Minute+50*time.Second))})
	// And gone five seconds later, with nothing else loaded.
	mon.events.observe(at, true, "0.34.4", "", true, inst(name), nil)
} // end of earlyEvent

// pageWith fetches the main page with the given cookies.
func pageWith(t *testing.T, h http.Handler, cookies ...*http.Cookie) string {
	// Mark this as a helper.
	t.Helper()
	// The request.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// Add the cookies.
	for _, c := range cookies {
		// One cookie.
		req.AddCookie(c)
	} // end of the loop
	// Run the handler.
	rec := httptest.NewRecorder()
	// Serve.
	h.ServeHTTP(rec, req)
	// The page.
	return rec.Body.String()
} // end of pageWith

// noticeIDFrom reads the event number out of the notice's form.
func noticeIDFrom(t *testing.T, page string) string {
	// Mark this as a helper.
	t.Helper()
	// Find the hidden field of the notice form.
	m := regexp.MustCompile(`<form method="post" action="/earlynotice">\s*<input type="hidden" name="token" value="[0-9a-f]+">\s*<input type="hidden" name="id" value="(\d+)">`).FindStringSubmatch(page)
	// The notice must be there.
	if m == nil {
		// Stop the test.
		t.Fatalf("the page has no notice form")
	} // end of the check
	// The number.
	return m[1]
} // end of noticeIDFrom

// TestEarlyNoticeShowsAndCanBeDismissed checks the notice, the Dismiss button, the cookie, and that a newer early unload shows it again.
func TestEarlyNoticeShowsAndCanBeDismissed(t *testing.T) {
	// The rig.
	h, mon, token := noticeRig(t)
	// A page before any early unload has no notice.
	if strings.Contains(pageWith(t, h), noticePanel) {
		// Report it.
		t.Fatalf("a notice appeared with no early unload")
	} // end of the quiet check
	// A model leaves early.
	earlyEvent(mon, "gone-g1:27b", time.Now())
	// The page now.
	page := pageWith(t, h)
	// The panel, the words, the bold label, the form, the button and the advice.
	for _, want := range []string{noticePanel, `role="status"`, "Model unloaded early: gone-g1:27b, about 4 min before its timer ended.", "<strong>Reason not known to this monitor:</strong> Ollama, another app or a command stopped it.", `action="/earlynotice"`, `>Dismiss</button>`, "Loading the larger model first can help."} {
		// Look for it.
		if !strings.Contains(page, want) {
			// Report the gap.
			t.Errorf("the page lacks %q", want)
		} // end of the check
	} // end of the loop
	// The notice comes before the event log on the page.
	if strings.Index(page, noticePanel) > strings.Index(page, `aria-labelledby="events-title"`) {
		// Report it.
		t.Errorf("the notice is not at the top")
	} // end of the order check
	// Its number.
	id := noticeIDFrom(t, page)
	// Dismiss it, as the button does.
	res := post(t, h, "/earlynotice", url.Values{"token": {token}, "id": {id}}, fromThisPage)
	// A redirect to the page.
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/" {
		// Report it.
		t.Errorf("dismiss: %d to %q", res.StatusCode, res.Header.Get("Location"))
	} // end of the redirect check
	// The cookie.
	var seen *http.Cookie
	// Find it.
	for _, c := range res.Cookies() {
		// The right one.
		if c.Name == noticeCookieName {
			// Keep it.
			seen = c
		} // end of the name check
	} // end of the loop
	// It holds the number, lasts a week, is hidden from scripts and is not sent from other sites.
	if seen == nil || seen.Value != id || !seen.HttpOnly || seen.MaxAge != noticeCookieMaxAge || seen.SameSite != http.SameSiteStrictMode {
		// Stop the test.
		t.Fatalf("cookie wrong: %+v", seen)
	} // end of the cookie check
	// With the cookie the notice is gone, also after another refresh.
	for i := 0; i < 2; i++ {
		// The page with the cookie.
		if strings.Contains(pageWith(t, h, seen), noticePanel) {
			// Report it.
			t.Errorf("the notice came back after Dismiss (refresh %d)", i+1)
		} // end of the check
	} // end of the refreshes
	// The event is still in the log, because dismissing only hides the notice.
	if !strings.Contains(pageWith(t, h, seen), "Model unloaded early: gone-g1:27b") {
		// Report it.
		t.Errorf("the log line vanished")
	} // end of the log check
	// A new early unload shows the notice again, although the old cookie is still there.
	earlyEvent(mon, "gone-g2:1b", time.Now().Add(20*time.Second))
	// The page.
	again := pageWith(t, h, seen)
	// The notice is back, about the new model.
	if !strings.Contains(again, noticePanel) || noticeIDFrom(t, again) == id {
		// Report it.
		t.Errorf("a new early unload did not show the notice")
	} // end of the new-event check
} // end of TestEarlyNoticeShowsAndCanBeDismissed

// TestEarlyNoticeHandlerRules checks that the Dismiss route refuses a wrong token, another site, a bad number and a GET, and sets no cookie then.
func TestEarlyNoticeHandlerRules(t *testing.T) {
	// The rig.
	h, _, token := noticeRig(t)
	// The cases.
	for name, tc := range map[string]struct {
		// form is what is sent.
		form url.Values
		// headers are the request headers.
		headers map[string]string
		// want is the expected status.
		want int
	}{
		"wrong token":  {url.Values{"token": {"0123456789abcdef0123456789abcdef"}, "id": {"123"}}, fromThisPage, http.StatusForbidden},
		"other site":   {url.Values{"token": {token}, "id": {"123"}}, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		"not a number": {url.Values{"token": {token}, "id": {"abc"}}, fromThisPage, http.StatusBadRequest},
		"too long":     {url.Values{"token": {token}, "id": {strings.Repeat("9", 40)}}, fromThisPage, http.StatusBadRequest},
		"script text":  {url.Values{"token": {token}, "id": {"1;<script>"}}, fromThisPage, http.StatusBadRequest},
		"no number":    {url.Values{"token": {token}}, fromThisPage, http.StatusBadRequest},
	} { // end of the cases
		// Send it.
		if res := post(t, h, "/earlynotice", tc.form, tc.headers); res.StatusCode != tc.want || len(res.Cookies()) != 0 {
			// Report it.
			t.Errorf("%s: %d (cookies %d), want %d without cookies", name, res.StatusCode, len(res.Cookies()), tc.want)
		} // end of the check
	} // end of the loop
	// A GET is not a route.
	if status, _, _ := get(t, h, http.MethodGet, "/earlynotice"); status != http.StatusMethodNotAllowed && status != http.StatusNotFound {
		// Report it.
		t.Errorf("GET gave %d", status)
	} // end of the GET check
} // end of TestEarlyNoticeHandlerRules

// TestEarlyNoticeOnlyWhenRecent checks that an early unload older than the window is a line in the log and no longer a notice.
func TestEarlyNoticeOnlyWhenRecent(t *testing.T) {
	// The rig.
	h, mon, _ := noticeRig(t)
	// An early unload two hours ago.
	earlyEvent(mon, "old-h:27b", time.Now().Add(-2*time.Hour))
	// The page.
	page := pageWith(t, h)
	// No notice, but the line is in the log.
	if strings.Contains(page, noticePanel) || !strings.Contains(page, "Model unloaded early: old-h:27b") {
		// Report it.
		t.Errorf("an old early unload: notice=%v", strings.Contains(page, noticePanel))
	} // end of the check
} // end of TestEarlyNoticeOnlyWhenRecent

// TestEarlyNoticeWhileDetailsAreFolded checks that folding the monitoring details does not hide the notice.
func TestEarlyNoticeWhileDetailsAreFolded(t *testing.T) {
	// The rig.
	h, mon, _ := noticeRig(t)
	// An early unload.
	earlyEvent(mon, "fold-i:27b", time.Now())
	// The page with the details folded away.
	page := pageWith(t, h, &http.Cookie{Name: detailsCookieName, Value: "closed"})
	// The log is hidden, the notice is not.
	if strings.Contains(page, `aria-labelledby="events-title"`) || !strings.Contains(page, noticePanel) {
		// Report it.
		t.Errorf("folded page: log shown=%v, notice shown=%v", strings.Contains(page, `aria-labelledby="events-title"`), strings.Contains(page, noticePanel))
	} // end of the check
} // end of TestEarlyNoticeWhileDetailsAreFolded

// TestEarlyNoticeInEachLanguage checks the notice, its button and its advice in German and French.
func TestEarlyNoticeInEachLanguage(t *testing.T) {
	// The rig.
	h, mon, _ := noticeRig(t)
	// An early unload with nothing else loaded.
	earlyEvent(mon, "lang-j:27b", time.Now())
	// What each language must show.
	want := map[string][]string{
		// German.
		"de": {`aria-label="Hinweis: Ein Modell wurde vorzeitig entladen"`, "Modell vorzeitig entladen: lang-j:27b, etwa 4 min vor Ablauf des Timers.", "<strong>Dieses Programm kennt den Grund nicht:</strong> Ollama, eine andere App oder ein Befehl hat es gestoppt.", ">Ausblenden</button>", "Zuerst das grössere Modell zu laden, kann helfen."},
		// French.
		"fr": {`aria-label="Avis : un modèle a été déchargé avant l&#39;heure"`, "Modèle déchargé avant l&#39;heure : lang-j:27b, environ 4 min avant la fin du minuteur.", "<strong>Ce programme ne connaît pas la raison :</strong> Ollama, une autre application ou une commande l&#39;a arrêté.", ">Masquer</button>", "abord le modèle le plus grand peut aider."},
	}
	// Check each language.
	for lang, wants := range want {
		// The page in that language.
		page := pageWith(t, h, &http.Cookie{Name: langCookieName, Value: lang})
		// Look for each text.
		for _, w := range wants {
			// Found?
			if !strings.Contains(page, w) {
				// Report the gap.
				t.Errorf("%s: the page lacks %q", lang, w)
			} // end of the check
		} // end of the texts
		// No English notice words are left in the notice itself.
		if i := strings.Index(page, noticePanel); i < 0 || strings.Contains(page[i:i+1500], "Model unloaded early") || strings.Contains(page[i:i+1500], ">Dismiss<") {
			// Report it.
			t.Errorf("%s: English words in the notice", lang)
		} // end of the English check
	} // end of the languages
} // end of TestEarlyNoticeInEachLanguage

// TestEarlyNoticeIsOnlyOnTheMainPage checks that another page stays quiet while a notice is waiting.
func TestEarlyNoticeIsOnlyOnTheMainPage(t *testing.T) {
	// The rig.
	h, mon, _ := noticeRig(t)
	// An early unload.
	earlyEvent(mon, "quiet-k:27b", time.Now())
	// The Settings page.
	status, _, body := get(t, h, http.MethodGet, "/settings")
	// It must load, without the notice.
	if status != http.StatusOK || strings.Contains(body, noticePanel) || strings.Contains(body, "/earlynotice") {
		// Report it.
		t.Errorf("settings page: status %d, notice present=%v", status, strings.Contains(body, noticePanel))
	} // end of the check
} // end of TestEarlyNoticeIsOnlyOnTheMainPage

// loadNoticeRig builds the page around a fake that can load models and a monitor of the test's own, with the memory reading and the waiting time fixed so the tests are quick; it returns the handler, the monitor and the token.
func loadNoticeRig(t *testing.T, f *loadFake) (http.Handler, *monitor, string) {
	// Mark this as a helper.
	t.Helper()
	// Keep the old settings and restore them afterwards.
	oldWait, oldMem := loadVerifyWait, availableMemoryFunc
	// Restore at the end.
	t.Cleanup(func() { loadVerifyWait, availableMemoryFunc = oldWait, oldMem })
	// Short waiting, so the test stays quick.
	loadVerifyWait = 500 * time.Millisecond
	// Plenty of free memory.
	availableMemoryFunc = func() (int64, error) { return 16e9, nil }
	// The fake, as a server.
	srv := f.start(t)
	// Its address, parsed the way the program does it.
	addr, err := resolve(srv.URL, "")
	// A bad address means the test itself is wrong.
	if err != nil {
		// Stop the test.
		t.Fatalf("bad test address: %v", err)
	} // end of the address check
	// A monitor of our own.
	mon := newMonitor()
	// The page around it.
	h := newWebHandlerWith(addr, time.Second, mon)
	// The first page carries the token and also sets the starting point of the log.
	_, _, body := get(t, h, http.MethodGet, "/")
	// Find the token.
	m := regexp.MustCompile(`name="token" value="([0-9a-f]{32})"`).FindStringSubmatch(body)
	// The page must carry one.
	if m == nil {
		// Stop the test.
		t.Fatalf("no token in the page")
	} // end of the token check
	// Hand everything back.
	return h, mon, m[1]
} // end of loadNoticeRig

// TestEarlyNoticeOnTheLoadPages checks the case from the user's machine: a model is loaded from the Load page, Ollama makes room by unloading another one, and the notice appears on the result page, with no main page opened in between.
func TestEarlyNoticeOnTheLoadPages(t *testing.T) {
	// A fake with nothing loaded yet.
	f := &loadFake{}
	// The rig.
	h, mon, token := loadNoticeRig(t, f)
	// The starting point of the log: another model is loaded, with 4 min 50 s of its timer left.
	mon.events.observe(time.Now(), true, "0.34.4", "", true, inst("alpha:1b", "embed:1b", "older:27b"), []loadedModel{withTimer("older:27b", time.Now().Add(4*time.Minute+50*time.Second))})
	// The warning page, with nothing to report yet.
	if body := bodyOf(post(t, h, "/load", url.Values{"token": {token}, "model": {"alpha:1b"}}, fromThisPage)); strings.Contains(body, noticePanel) {
		// Report it.
		t.Fatalf("a notice appeared before anything left early")
	} // end of the quiet check
	// The load: the fake now reports alpha:1b as loaded and the older model as gone, which is what Ollama's making room looks like.
	res := post(t, h, "/load/confirm", url.Values{"token": {token}, "model": {"alpha:1b"}}, fromThisPage)
	// It must answer 200.
	if res.StatusCode != http.StatusOK {
		// Stop the test.
		t.Fatalf("status %d, want 200", res.StatusCode)
	} // end of the status check
	// The result page.
	done := bodyOf(res)
	// The notice, naming the model that loaded as the probable reason, with a Dismiss button that goes to the token-checked route.
	for _, want := range []string{noticePanel, "Model unloaded early: older:27b, about 4 min before its timer ended.", "<strong>Probable reason:</strong> Ollama unloaded it to make room for alpha:1b.", `action="/earlynotice"`, `>Dismiss</button>`} {
		// Look for it.
		if !strings.Contains(done, want) {
			// Report the gap.
			t.Errorf("the result page lacks %q", want)
		} // end of the check
	} // end of the loop
	// The log learned about the load although no main page was opened.
	if got := lockedTexts(mon.events); !strings.Contains(strings.Join(got, "\n"), "Model loaded: alpha:1b") {
		// Report it.
		t.Errorf("the log did not see the load: %q", got)
	} // end of the log check
	// The warning page of the next load shows the same words, but without a Dismiss button, because it is waiting for a decision.
	next := bodyOf(post(t, h, "/load", url.Values{"token": {token}, "model": {"embed:1b"}}, fromThisPage))
	// The notice is there, the button is not.
	if !strings.Contains(next, noticePanel) || strings.Contains(next, `action="/earlynotice"`) || !strings.Contains(next, "Model unloaded early: older:27b") {
		// Report it.
		t.Errorf("warning page: notice=%v, dismiss form=%v", strings.Contains(next, noticePanel), strings.Contains(next, `action="/earlynotice"`))
	} // end of the warning check
	// Dismissing on the result page sets the cookie, after which neither Load page shows the notice.
	id := noticeIDFrom(t, done)
	// Send the dismissal.
	dis := post(t, h, "/earlynotice", url.Values{"token": {token}, "id": {id}}, fromThisPage)
	// Take the cookie.
	var seen *http.Cookie
	// Find it.
	for _, c := range dis.Cookies() {
		// The right one.
		if c.Name == noticeCookieName {
			// Keep it.
			seen = c
		} // end of the name check
	} // end of the loop
	// It must exist.
	if seen == nil {
		// Stop the test.
		t.Fatalf("no cookie after Dismiss")
	} // end of the cookie check
	// Ask for the warning page with the cookie.
	req := httptest.NewRequest(http.MethodPost, "/load", strings.NewReader(url.Values{"token": {token}, "model": {"embed:1b"}}.Encode()))
	// A form.
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// From this page.
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	// The cookie.
	req.AddCookie(seen)
	// Serve it.
	rec := httptest.NewRecorder()
	// Run.
	h.ServeHTTP(rec, req)
	// No notice any more.
	if strings.Contains(rec.Body.String(), noticePanel) {
		// Report it.
		t.Errorf("the notice came back on the warning page after Dismiss")
	} // end of the dismissed check
} // end of TestEarlyNoticeOnTheLoadPages

// TestEarlyNoticeOnTheLoadPagesInGerman checks the notice, with and without the button, in German.
func TestEarlyNoticeOnTheLoadPagesInGerman(t *testing.T) {
	// A fake with nothing loaded yet.
	f := &loadFake{}
	// The rig.
	h, mon, token := loadNoticeRig(t, f)
	// An early unload with nothing else loaded.
	earlyEvent(mon, "lang-m:27b", time.Now())
	// The German cookie.
	de := &http.Cookie{Name: langCookieName, Value: "de"}
	// The warning page in German.
	req := httptest.NewRequest(http.MethodPost, "/load", strings.NewReader(url.Values{"token": {token}, "model": {"alpha:1b"}}.Encode()))
	// A form.
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// From this page.
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	// The language.
	req.AddCookie(de)
	// Serve it.
	rec := httptest.NewRecorder()
	// Run.
	h.ServeHTTP(rec, req)
	// The page.
	page := rec.Body.String()
	// The German words are there, without the button, and no English notice words.
	for _, want := range []string{noticePanel, "Modell vorzeitig entladen: lang-m:27b, etwa 4 min vor Ablauf des Timers.", "<strong>Dieses Programm kennt den Grund nicht:</strong>"} {
		// Look for it.
		if !strings.Contains(page, want) {
			// Report the gap.
			t.Errorf("the German warning page lacks %q", want)
		} // end of the check
	} // end of the loop
	// No English words of the notice and no button.
	if strings.Contains(page, "Model unloaded early") || strings.Contains(page, `action="/earlynotice"`) {
		// Report it.
		t.Errorf("English words or a Dismiss button on the German warning page")
	} // end of the English check
} // end of TestEarlyNoticeOnTheLoadPagesInGerman
